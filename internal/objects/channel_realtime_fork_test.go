package objects

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/looplj/axonhub/llm"
)

// Guards the fork override in IsRealtimeAPIFormat (CUSTOM_BRANCH_RULES.md section 6): the custom
// relay's "openai/realtime" endpoint stays an ordinary endpoint, while upstream's channel-owned
// Realtime protocols still identify as Realtime.
func TestIsRealtimeAPIFormat_CustomRelayEndpointIsOrdinary(t *testing.T) {
	require.False(t, IsRealtimeAPIFormat("openai/realtime"))
	require.False(t, IsRealtimeAPIFormat(" OpenAI/Realtime "))
	require.True(t, IsRealtimeAPIFormat(llm.APIFormatOpenAIRealtimeWebSocket.String()))
	require.True(t, IsRealtimeAPIFormat(llm.APIFormatQwenRealtimeWebSocket.String()))
}
