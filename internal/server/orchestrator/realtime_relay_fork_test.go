package orchestrator

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/looplj/axonhub/internal/ent/channel"
	"github.com/looplj/axonhub/internal/objects"
)

func TestRealtimeRelay_PartitionsChannelsWithUpstreamGateway(t *testing.T) {
	ctx, client := setupTest(t)

	client.Channel.Create().
		SetType(channel.TypeOpenai).
		SetName("upstream-gateway").
		SetBaseURL("https://api.openai.com/v1").
		SetCredentials(objects.ChannelCredentials{APIKey: "sk-upstream"}).
		SetSupportedModels([]string{"gpt-realtime-2.1"}).
		SetDefaultTestModel("gpt-realtime-2.1").
		SetStatus(channel.StatusEnabled).
		SetSettings(&objects.ChannelSettings{Realtime: &objects.ChannelRealtimeConfig{
			Enabled:  true,
			Protocol: "openai/realtime-ws",
			BaseURL:  "wss://api.openai.com",
			Path:     "/v1/realtime",
		}}).
		SaveX(ctx)

	client.Channel.Create().
		SetType(channel.TypeOpenai).
		SetName("ordinary-relay").
		SetBaseURL("https://api.openai.com/v1").
		SetCredentials(objects.ChannelCredentials{APIKey: "sk-relay"}).
		SetSupportedModels([]string{"gpt-realtime"}).
		SetDefaultTestModel("gpt-realtime").
		SetStatus(channel.StatusEnabled).
		SaveX(ctx)

	orch := newRealtimeTestOrchestrator(t, client)

	require.True(t, orch.RealtimeGatewayServes(ctx, "gpt-realtime-2.1"), "a channel with settings.realtime is served by upstream's gateway")
	require.False(t, orch.RealtimeGatewayServes(ctx, "gpt-realtime"), "an ordinary channel is not an upstream gateway candidate")
	require.False(t, orch.RealtimeGatewayServes(ctx, ""))
	require.False(t, (*ChatCompletionOrchestrator)(nil).RealtimeGatewayServes(ctx, "gpt-realtime-2.1"))
}
