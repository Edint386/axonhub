package orchestrator

import (
	"context"
	"strings"

	"github.com/samber/lo"

	"github.com/looplj/axonhub/llm"
)

// RealtimeRelayRequestType is the request type used by the custom realtime relay for channel
// selection. Upstream's RequestTypeRealtime only selects channels with settings.realtime enabled
// (or an explicit openai/realtime endpoint), so the relay selects with its own request type, which
// keeps ordinary channels and excludes RealtimeOnly gateway channels. Persisted request metadata
// still uses "realtime".
const RealtimeRelayRequestType llm.RequestType = "realtime_relay"

// RealtimeGatewayServes reports whether upstream's Realtime gateway has at least one candidate
// for model. An empty model or a nil receiver is not served by the gateway (the request stays
// on the custom relay). The check is used by request dispatch before authentication.
func (processor *ChatCompletionOrchestrator) RealtimeGatewayServes(ctx context.Context, model string) bool {
	if processor == nil || strings.TrimSpace(model) == "" {
		return false
	}
	if processor.channelSelector == nil {
		return false
	}
	candidates, err := processor.channelSelector.Select(ctx, &llm.Request{
		Model:       model,
		RequestType: llm.RequestTypeRealtime,
		APIFormat:   llm.APIFormatOpenAIRealtime,
		Stream:      lo.ToPtr(true),
	})
	return err == nil && len(candidates) > 0
}
