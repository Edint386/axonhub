package biz

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"
	"github.com/shopspring/decimal"

	"github.com/looplj/axonhub/internal/authz"
	"github.com/looplj/axonhub/internal/contexts"
	"github.com/looplj/axonhub/internal/ent"
	"github.com/looplj/axonhub/internal/ent/usagelog"
	"github.com/looplj/axonhub/internal/log"
	"github.com/looplj/axonhub/internal/objects"
	"github.com/looplj/axonhub/internal/pkg/xtime"
)

// ErrCurrentAPIKeyRequired reports a missing or mismatched API-key identity.
var ErrCurrentAPIKeyRequired = errors.New("current API key authentication required")

type QuotaWindow struct {
	Start        *time.Time
	End          *time.Time
	EndInclusive bool
}

type QuotaUsage struct {
	RequestCount int64
	TotalTokens  int64
	TotalCost    decimal.Decimal
}

type QuotaCheckResult struct {
	Allowed bool
	Message string
	Window  QuotaWindow
}

type QuotaResult struct {
	Window QuotaWindow
	Usage  QuotaUsage
}

type QuotaService struct {
	ent    *ent.Client
	system *SystemService
}

func NewQuotaService(entClient *ent.Client, systemService *SystemService) *QuotaService {
	return &QuotaService{ent: entClient, system: systemService}
}

// CurrentAPIKeyUsage returns all-time usage for the authenticated API key. It
// accepts no target identifier and fails closed if the principal and key entity
// do not identify the same key.
func (s *QuotaService) CurrentAPIKeyUsage(ctx context.Context) (QuotaUsage, error) {
	principal, ok := authz.GetPrincipal(ctx)
	apiKey, keyOK := contexts.GetAPIKey(ctx)
	if !ok || !principal.IsAPIKey() || principal.APIKeyID == nil || *principal.APIKeyID <= 0 ||
		!keyOK || apiKey == nil || apiKey.ID != *principal.APIKeyID {
		return QuotaUsage{}, ErrCurrentAPIKeyRequired
	}

	// Capture the authenticated ID before GetQuota detaches host reads from the
	// caller's identity and request-scoped values.
	apiKeyID := apiKey.ID
	result, err := s.GetQuota(ctx, apiKeyID, &objects.APIKeyQuota{
		Period: objects.APIKeyQuotaPeriod{Type: objects.APIKeyQuotaPeriodTypeAllTime},
	})
	if err != nil {
		return QuotaUsage{}, err
	}

	return result.Usage, nil
}

func (s *QuotaService) CheckAPIKeyQuota(ctx context.Context, apiKeyID int, quota *objects.APIKeyQuota) (QuotaCheckResult, error) {
	return s.checkQuota(ctx, quota, nil, "quota-api-key", func(bypassCtx context.Context, window QuotaWindow, needTokens bool, needCost bool) (QuotaUsage, error) {
		reqCount, err := s.requestCount(bypassCtx, s.ent.UsageLog.Query().Where(usagelog.APIKeyIDEQ(apiKeyID)), window)
		if err != nil {
			return QuotaUsage{}, err
		}

		usageAgg, err := s.usageAgg(bypassCtx, s.ent.UsageLog.Query().Where(usagelog.APIKeyIDEQ(apiKeyID)), window, needTokens, needCost)
		if err != nil {
			return QuotaUsage{}, err
		}

		return QuotaUsage{
			RequestCount: reqCount,
			TotalTokens:  usageAgg.TotalTokens,
			TotalCost:    usageAgg.TotalCost,
		}, nil
	})
}

// CheckChannelQuota checks a channel quota. timezone is the channel's
// QuotaTimezone; calendar periods use it, falling back to the system timezone.
func (s *QuotaService) CheckChannelQuota(ctx context.Context, channelID int, quota *objects.APIKeyQuota, timezone *string) (QuotaCheckResult, error) {
	return s.checkQuota(ctx, quota, s.channelQuotaLocation(ctx, quota, timezone), "quota-channel", func(bypassCtx context.Context, window QuotaWindow, needTokens bool, needCost bool) (QuotaUsage, error) {
		reqCount, err := s.requestCount(bypassCtx, s.ent.UsageLog.Query().Where(usagelog.ChannelIDEQ(channelID)), window)
		if err != nil {
			return QuotaUsage{}, err
		}

		usageAgg, err := s.usageAgg(bypassCtx, s.ent.UsageLog.Query().Where(usagelog.ChannelIDEQ(channelID)), window, needTokens, needCost)
		if err != nil {
			return QuotaUsage{}, err
		}

		return QuotaUsage{
			RequestCount: reqCount,
			TotalTokens:  usageAgg.TotalTokens,
			TotalCost:    usageAgg.TotalCost,
		}, nil
	})
}

type quotaUsageLoader func(ctx context.Context, window QuotaWindow, needTokens bool, needCost bool) (QuotaUsage, error)

// checkQuota evaluates quota in loc; a nil loc means the system timezone.
func (s *QuotaService) checkQuota(ctx context.Context, quota *objects.APIKeyQuota, loc *time.Location, bypassReason string, loadUsage quotaUsageLoader) (QuotaCheckResult, error) {
	if quota == nil {
		return QuotaCheckResult{Allowed: true}, nil
	}

	if loc == nil {
		loc = s.system.TimeLocation(ctx)
	}

	window, err := quotaWindow(xtime.UTCNow(), quota.Period, loc)
	if err != nil {
		return QuotaCheckResult{}, err
	}

	usage, err := authz.RunWithSystemBypass(ctx, bypassReason, func(bypassCtx context.Context) (QuotaUsage, error) {
		return loadUsage(bypassCtx, window, quota.TotalTokens != nil, quota.Cost != nil)
	})
	if err != nil {
		return QuotaCheckResult{}, err
	}

	if quota.Requests != nil && usage.RequestCount >= *quota.Requests {
		return QuotaCheckResult{
			Allowed: false,
			Message: fmt.Sprintf("requests quota exceeded: %d/%d", usage.RequestCount, *quota.Requests),
			Window:  window,
		}, nil
	}

	if quota.TotalTokens != nil && usage.TotalTokens >= *quota.TotalTokens {
		return QuotaCheckResult{
			Allowed: false,
			Message: fmt.Sprintf("total_tokens quota exceeded: %d/%d", usage.TotalTokens, *quota.TotalTokens),
			Window:  window,
		}, nil
	}

	if quota.Cost != nil && usage.TotalCost.GreaterThanOrEqual(*quota.Cost) {
		return QuotaCheckResult{
			Allowed: false,
			Message: fmt.Sprintf("cost quota exceeded: %s/%s", usage.TotalCost.String(), quota.Cost.String()),
			Window:  window,
		}, nil
	}

	return QuotaCheckResult{
		Allowed: true,
		Window:  window,
	}, nil
}

// ProfileQuotaUsage is the per-profile quota usage of an API key, shared by the
// admin and OpenAPI GraphQL resolvers so the "iterate profiles → GetQuota" logic
// lives in one place.
type ProfileQuotaUsage struct {
	ProfileName string
	Quota       *objects.APIKeyQuota
	Window      QuotaWindow
	Usage       QuotaUsage
}

// ProfileQuotaUsages returns the realtime quota usage for every profile on the
// given API key that has a quota configured. The caller is responsible for
// loading the key (and thereby applying authorization); this method only reads
// usage aggregates for the key's id.
func (s *QuotaService) ProfileQuotaUsages(ctx context.Context, apiKey *ent.APIKey) ([]ProfileQuotaUsage, error) {
	if apiKey.Profiles == nil || len(apiKey.Profiles.Profiles) == 0 {
		return nil, nil
	}

	out := make([]ProfileQuotaUsage, 0, len(apiKey.Profiles.Profiles))

	for _, p := range apiKey.Profiles.Profiles {
		if p.Quota == nil {
			continue
		}

		res, err := s.GetQuota(ctx, apiKey.ID, p.Quota)
		if err != nil {
			return nil, err
		}

		out = append(out, ProfileQuotaUsage{
			ProfileName: p.Name,
			Quota:       p.Quota,
			Window:      res.Window,
			Usage:       res.Usage,
		})
	}

	return out, nil
}

func (s *QuotaService) GetQuota(ctx context.Context, apiKeyID int, quota *objects.APIKeyQuota) (QuotaResult, error) {
	return s.getQuota(ctx, quota, nil, "quota-api-key", func(bypassCtx context.Context, window QuotaWindow, needTokens bool, needCost bool) (QuotaUsage, error) {
		reqCount, err := s.requestCount(bypassCtx, s.ent.UsageLog.Query().Where(usagelog.APIKeyIDEQ(apiKeyID)), window)
		if err != nil {
			return QuotaUsage{}, err
		}

		usageAgg, err := s.usageAgg(bypassCtx, s.ent.UsageLog.Query().Where(usagelog.APIKeyIDEQ(apiKeyID)), window, needTokens, needCost)
		if err != nil {
			return QuotaUsage{}, err
		}

		return QuotaUsage{
			RequestCount: reqCount,
			TotalTokens:  usageAgg.TotalTokens,
			TotalCost:    usageAgg.TotalCost,
		}, nil
	})
}

// GetChannelQuota reports a channel quota's usage in the channel's own
// QuotaTimezone (see CheckChannelQuota).
func (s *QuotaService) GetChannelQuota(ctx context.Context, channelID int, quota *objects.APIKeyQuota, timezone *string) (QuotaResult, error) {
	return s.getQuota(ctx, quota, s.channelQuotaLocation(ctx, quota, timezone), "quota-channel", func(bypassCtx context.Context, window QuotaWindow, needTokens bool, needCost bool) (QuotaUsage, error) {
		reqCount, err := s.requestCount(bypassCtx, s.ent.UsageLog.Query().Where(usagelog.ChannelIDEQ(channelID)), window)
		if err != nil {
			return QuotaUsage{}, err
		}

		usageAgg, err := s.usageAgg(bypassCtx, s.ent.UsageLog.Query().Where(usagelog.ChannelIDEQ(channelID)), window, needTokens, needCost)
		if err != nil {
			return QuotaUsage{}, err
		}

		return QuotaUsage{
			RequestCount: reqCount,
			TotalTokens:  usageAgg.TotalTokens,
			TotalCost:    usageAgg.TotalCost,
		}, nil
	})
}

// getQuota reports quota usage in loc; a nil loc means the system timezone.
func (s *QuotaService) getQuota(ctx context.Context, quota *objects.APIKeyQuota, loc *time.Location, bypassReason string, loadUsage quotaUsageLoader) (QuotaResult, error) {
	if quota == nil {
		return QuotaResult{}, nil
	}

	if loc == nil {
		loc = s.system.TimeLocation(ctx)
	}

	window, err := quotaWindow(xtime.UTCNow(), quota.Period, loc)
	if err != nil {
		return QuotaResult{}, err
	}

	// The caller authorized access to the key or channel; the usage aggregates are host reads.
	usage, err := authz.RunAsHost(ctx, s.ent, bypassReason, func(hostCtx context.Context) (QuotaUsage, error) {
		return loadUsage(hostCtx, window, true, true)
	})
	if err != nil {
		return QuotaResult{}, err
	}

	return QuotaResult{
		Window: window,
		Usage:  usage,
	}, nil
}

// NormalizeQuotaTimezone trims a channel QuotaTimezone in place and rejects a
// value that is not a loadable IANA timezone. Nil and blank values mean the
// system timezone; a blank value stays a pointer to "" so an explicit choice of
// the system timezone is not mistaken for an omitted field. "Local" is rejected
// because it is the server process timezone, not the system setting.
func NormalizeQuotaTimezone(timezone *string) error {
	if timezone == nil {
		return nil
	}

	tz := strings.TrimSpace(*timezone)
	*timezone = tz
	if tz == "" {
		return nil
	}

	if strings.EqualFold(tz, "Local") {
		return fmt.Errorf("unknown timezone %q", tz)
	}

	if _, err := loadQuotaLocation(tz); err != nil {
		return fmt.Errorf("unknown timezone %q", tz)
	}

	return nil
}

// quotaLocations caches time.LoadLocation results, failures included, per name;
// channel quotas are checked on every routed request and LoadLocation reads the
// zone data each time.
var quotaLocations sync.Map

type quotaLocationResult struct {
	loc *time.Location
	err error
}

func loadQuotaLocation(name string) (*time.Location, error) {
	if cached, ok := quotaLocations.Load(name); ok {
		result := cached.(quotaLocationResult)

		return result.loc, result.err
	}

	loc, err := time.LoadLocation(name)
	quotaLocations.Store(name, quotaLocationResult{loc: loc, err: err})

	return loc, err
}

// channelQuotaLocation returns the location a channel quota is evaluated in, or
// nil for the system timezone. Only calendar periods depend on a timezone, so
// other periods skip the lookup. A stored value that does not load (for example
// from a backup) falls back to the system timezone rather than failing routing.
func (s *QuotaService) channelQuotaLocation(ctx context.Context, quota *objects.APIKeyQuota, timezone *string) *time.Location {
	if quota == nil || quota.Period.Type != objects.APIKeyQuotaPeriodTypeCalendarDuration {
		return nil
	}

	tz := strings.TrimSpace(lo.FromPtr(timezone))
	if tz == "" || strings.EqualFold(tz, "Local") {
		return nil
	}

	loc, err := loadQuotaLocation(tz)
	if err != nil {
		if _, warned := quotaLocationWarnings.LoadOrStore(tz, struct{}{}); !warned {
			log.Warn(ctx, "invalid channel quota timezone, using the system timezone",
				log.String("timezone", tz),
				log.Cause(err),
			)
		}

		return nil
	}

	return loc
}

// quotaLocationWarnings logs an unloadable channel quota timezone once per name.
var quotaLocationWarnings sync.Map

func ValidateQuota(q *objects.APIKeyQuota) error {
	if q == nil {
		return nil
	}

	if q.Requests == nil && q.TotalTokens == nil && q.Cost == nil {
		return fmt.Errorf("must set at least one limit")
	}

	if q.Requests != nil && *q.Requests <= 0 {
		return fmt.Errorf("requests must be positive")
	}

	if q.TotalTokens != nil && *q.TotalTokens <= 0 {
		return fmt.Errorf("totalTokens must be positive")
	}

	if q.Cost != nil && q.Cost.IsNegative() {
		return fmt.Errorf("cost must be non-negative")
	}

	switch q.Period.Type {
	case objects.APIKeyQuotaPeriodTypeAllTime:
	case objects.APIKeyQuotaPeriodTypePastDuration:
		if q.Period.PastDuration == nil {
			return fmt.Errorf("period.pastDuration is required")
		}

		if q.Period.PastDuration.Value <= 0 {
			return fmt.Errorf("period.pastDuration.value must be positive")
		}

		switch q.Period.PastDuration.Unit {
		case objects.APIKeyQuotaPastDurationUnitMinute, objects.APIKeyQuotaPastDurationUnitHour, objects.APIKeyQuotaPastDurationUnitDay:
		default:
			return fmt.Errorf("period.pastDuration.unit is invalid")
		}
	case objects.APIKeyQuotaPeriodTypeCalendarDuration:
		if q.Period.CalendarDuration == nil {
			return fmt.Errorf("period.calendarDuration is required")
		}

		switch q.Period.CalendarDuration.Unit {
		case objects.APIKeyQuotaCalendarDurationUnitDay, objects.APIKeyQuotaCalendarDurationUnitMonth:
		default:
			return fmt.Errorf("period.calendarDuration.unit is invalid")
		}
	default:
		return fmt.Errorf("period.type is invalid")
	}

	return nil
}

func quotaWindow(now time.Time, period objects.APIKeyQuotaPeriod, loc *time.Location) (QuotaWindow, error) {
	if loc == nil {
		loc = time.UTC
	}

	switch period.Type {
	case objects.APIKeyQuotaPeriodTypeAllTime:
		end := now
		return QuotaWindow{End: &end, EndInclusive: true}, nil
	case objects.APIKeyQuotaPeriodTypePastDuration:
		if period.PastDuration == nil {
			return QuotaWindow{}, fmt.Errorf("pastDuration is required")
		}

		if period.PastDuration.Value <= 0 {
			return QuotaWindow{}, fmt.Errorf("pastDuration.value must be positive")
		}

		var d time.Duration

		switch period.PastDuration.Unit {
		case objects.APIKeyQuotaPastDurationUnitMinute:
			d = time.Duration(period.PastDuration.Value) * time.Minute
		case objects.APIKeyQuotaPastDurationUnitHour:
			d = time.Duration(period.PastDuration.Value) * time.Hour
		case objects.APIKeyQuotaPastDurationUnitDay:
			d = time.Duration(period.PastDuration.Value) * 24 * time.Hour
		default:
			return QuotaWindow{}, fmt.Errorf("unknown pastDuration.unit: %s", period.PastDuration.Unit)
		}

		start := now.Add(-d)
		end := now

		return QuotaWindow{Start: &start, End: &end, EndInclusive: true}, nil
	case objects.APIKeyQuotaPeriodTypeCalendarDuration:
		if period.CalendarDuration == nil {
			return QuotaWindow{}, fmt.Errorf("calendarDuration is required")
		}

		switch period.CalendarDuration.Unit {
		case objects.APIKeyQuotaCalendarDurationUnitDay:
			nowLocal := now.In(loc)
			startLocal := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, loc)
			endLocal := startLocal.AddDate(0, 0, 1)
			start := startLocal.UTC()
			end := endLocal.UTC()

			return QuotaWindow{Start: &start, End: &end}, nil
		case objects.APIKeyQuotaCalendarDurationUnitMonth:
			nowLocal := now.In(loc)
			startLocal := time.Date(nowLocal.Year(), nowLocal.Month(), 1, 0, 0, 0, 0, loc)
			endLocal := startLocal.AddDate(0, 1, 0)
			start := startLocal.UTC()
			end := endLocal.UTC()

			return QuotaWindow{Start: &start, End: &end}, nil
		default:
			return QuotaWindow{}, fmt.Errorf("unknown calendarDuration.unit: %s", period.CalendarDuration.Unit)
		}
	default:
		return QuotaWindow{}, fmt.Errorf("unknown period.type: %s", period.Type)
	}
}

func (s *QuotaService) requestCount(ctx context.Context, q *ent.UsageLogQuery, window QuotaWindow) (int64, error) {
	if window.Start != nil {
		q = q.Where(usagelog.CreatedAtGTE(*window.Start))
	}

	if window.End != nil {
		if window.EndInclusive {
			q = q.Where(usagelog.CreatedAtLTE(*window.End))
		} else {
			q = q.Where(usagelog.CreatedAtLT(*window.End))
		}
	}

	n, err := q.Count(ctx)
	if err != nil {
		return 0, err
	}

	return int64(n), nil
}

type usageAggResult struct {
	TotalTokens int64
	TotalCost   decimal.Decimal
}

func (s *QuotaService) usageAgg(ctx context.Context, baseQuery *ent.UsageLogQuery, window QuotaWindow, needTokens bool, needCost bool) (usageAggResult, error) {
	if !needTokens && !needCost {
		return usageAggResult{}, nil
	}

	queryAgg := func(q *ent.UsageLogQuery) (usageAggResult, error) {
		if window.Start != nil {
			q = q.Where(usagelog.CreatedAtGTE(*window.Start))
		}

		if window.End != nil {
			if window.EndInclusive {
				q = q.Where(usagelog.CreatedAtLTE(*window.End))
			} else {
				q = q.Where(usagelog.CreatedAtLT(*window.End))
			}
		}

		switch {
		case needTokens && needCost:
			type row struct {
				TotalTokens int64   `json:"total_tokens"`
				TotalCost   float64 `json:"total_cost"`
			}

			var rows []row

			err := q.Modify(func(s *sql.Selector) {
				s.Select(
					sql.As(fmt.Sprintf("COALESCE(SUM(%s), 0)", s.C(usagelog.FieldTotalTokens)), "total_tokens"),
					sql.As(fmt.Sprintf("COALESCE(SUM(%s), 0)", s.C(usagelog.FieldTotalCost)), "total_cost"),
				)
			}).Scan(ctx, &rows)
			if err != nil {
				return usageAggResult{}, err
			}

			if len(rows) == 0 {
				return usageAggResult{TotalCost: decimal.Zero}, nil
			}

			return usageAggResult{
				TotalTokens: rows[0].TotalTokens,
				TotalCost:   decimal.NewFromFloat(rows[0].TotalCost),
			}, nil
		case needTokens:
			type row struct {
				TotalTokens int64 `json:"total_tokens"`
			}

			var rows []row

			err := q.Modify(func(s *sql.Selector) {
				s.Select(
					sql.As(fmt.Sprintf("COALESCE(SUM(%s), 0)", s.C(usagelog.FieldTotalTokens)), "total_tokens"),
				)
			}).Scan(ctx, &rows)
			if err != nil {
				return usageAggResult{}, err
			}

			if len(rows) == 0 {
				return usageAggResult{TotalCost: decimal.Zero}, nil
			}

			return usageAggResult{TotalTokens: rows[0].TotalTokens, TotalCost: decimal.Zero}, nil
		default:
			type row struct {
				TotalCost float64 `json:"total_cost"`
			}

			var rows []row

			err := q.Modify(func(s *sql.Selector) {
				s.Select(
					sql.As(fmt.Sprintf("COALESCE(SUM(%s), 0)", s.C(usagelog.FieldTotalCost)), "total_cost"),
				)
			}).Scan(ctx, &rows)
			if err != nil {
				return usageAggResult{}, err
			}

			if len(rows) == 0 {
				return usageAggResult{TotalCost: decimal.Zero}, nil
			}

			return usageAggResult{TotalCost: decimal.NewFromFloat(rows[0].TotalCost)}, nil
		}
	}

	agg1, err := queryAgg(baseQuery)
	if err != nil {
		return usageAggResult{}, err
	}

	//  Compatible with old usage log without api_key_id.
	//  DO NOT NEED FOR NOW.
	// agg2, err := queryAgg(s.ent.UsageLog.Query().Where(
	// 	usagelog.APIKeyIDIsNil(),
	// 	usagelog.HasRequestWith(request.APIKeyIDEQ(apiKeyID)),
	// ))
	// if err != nil {
	// 	return usageAggResult{}, err
	// }

	return usageAggResult{
		TotalTokens: agg1.TotalTokens, // + agg2.TotalTokens,
		TotalCost:   agg1.TotalCost,   // .Add(agg2.TotalCost),
	}, nil
}
