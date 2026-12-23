package orchestrator

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/looplj/axonhub/internal/contexts"
	"github.com/looplj/axonhub/internal/ent"
	entrequest "github.com/looplj/axonhub/internal/ent/request"
	"github.com/looplj/axonhub/internal/server/biz"
)

// RequestCount is a real-traffic aggregate: it is incremented at selection time and
// feeds the round-robin load score. A synthetic probe must not enter it, because the
// recording side leaves the same counter alone for a probe -- an increment here would
// have nothing to balance it and would make the channel look busier than its callers
// made it.
func TestTrackSelectionSkipsSyntheticProbeTraffic(t *testing.T) {
	candidate := &ChannelModelsCandidate{Channel: &biz.Channel{Channel: &ent.Channel{ID: 3}}}

	t.Run("real traffic is counted", func(t *testing.T) {
		tracker := &mockSelectionTracker{selections: make(map[int]int)}
		lb := NewLoadBalancer(nil, tracker)

		lb.TrackSelection(context.Background(), candidate)
		lb.TrackSelection(contexts.WithSource(context.Background(), entrequest.SourceAPI), candidate)
		lb.TrackSelection(contexts.WithSource(context.Background(), entrequest.SourcePlayground), candidate)

		require.Equal(t, 3, tracker.selections[3])
	})

	t.Run("probe traffic is refused", func(t *testing.T) {
		tracker := &mockSelectionTracker{selections: make(map[int]int)}
		lb := NewLoadBalancer(nil, tracker)

		lb.TrackSelection(contexts.WithSource(context.Background(), entrequest.SourceTest), candidate)

		require.Empty(t, tracker.selections)
	})
}

// A probe may sort channels while diagnosing them, but it must not consume the
// shared strict round-robin cursor. Otherwise health checks would silently move
// the real-traffic rotation forward even though they never count as traffic.
func TestStrictRoundRobinProbeDoesNotConsumeCursor(t *testing.T) {
	ctx := context.Background()
	probeCtx := contexts.WithSource(ctx, entrequest.SourceTest)
	lb := NewLoadBalancer(nil, nil, NewRoundRobinStrategy()).
		WithoutWeightTieBreaker().
		WithRoundRobinHealthFilter(NewRoundRobinHealthStrategy()).
		WithStrictRoundRobinCursor()

	candidates := []*ChannelModelsCandidate{
		{Channel: &biz.Channel{Channel: &ent.Channel{ID: 1}}, Priority: 0},
		{Channel: &biz.Channel{Channel: &ent.Channel{ID: 2}}, Priority: 0},
		{Channel: &biz.Channel{Channel: &ent.Channel{ID: 3}}, Priority: 0},
	}

	require.Equal(t, 1, lb.Sort(probeCtx, candidates, "gpt-4", false, 1)[0].Channel.ID)
	require.Equal(t, 1, lb.Sort(probeCtx, candidates, "gpt-4", false, 1)[0].Channel.ID)

	require.Equal(t, 1, lb.Sort(ctx, candidates, "gpt-4", false, 1)[0].Channel.ID)
	require.Equal(t, 2, lb.Sort(ctx, candidates, "gpt-4", false, 1)[0].Channel.ID)
	require.Equal(t, 3, lb.Sort(ctx, candidates, "gpt-4", false, 1)[0].Channel.ID)
}
