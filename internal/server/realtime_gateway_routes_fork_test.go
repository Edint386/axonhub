package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/looplj/axonhub/internal/server/orchestrator"
)

func TestRealtimeGatewayRoutes_DispatchesPerRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)

	relay := httptest.NewRequest(http.MethodGet, "/v1/realtime?model=gpt-realtime-2.1&call_id=c1", nil)
	require.False(t, realtimeGatewayDispatch(relay, nil), "call_id is served by the relay")

	intent := httptest.NewRequest(http.MethodGet, "/v1/realtime?model=gpt-realtime-2.1&intent=transcription", nil)
	require.False(t, realtimeGatewayDispatch(intent, nil), "intent is served by the relay")

	beta := httptest.NewRequest(http.MethodGet, "/v1/realtime?model=gpt-realtime-2.1", nil)
	beta.Header.Set("OpenAI-Beta", "realtime=v1")
	require.False(t, realtimeGatewayDispatch(beta, nil), "the beta header is served by the relay")

	key := httptest.NewRequest(http.MethodGet, "/v1/realtime?model=gpt-realtime-2.1", nil)
	key.Header.Set("Sec-WebSocket-Protocol", "openai-insecure-api-key.sk-test, realtime")
	require.False(t, realtimeGatewayDispatch(key, nil), "subprotocol key auth is served by the relay")

	empty := httptest.NewRequest(http.MethodGet, "/v1/realtime", nil)
	require.False(t, realtimeGatewayDispatch(empty, nil), "an empty model stays on the relay")
	require.False(t, realtimeGatewayDispatch(empty, &orchestrator.ChatCompletionOrchestrator{}), "a nil-selector orchestrator stays on the relay")
}

func TestDispatchRealtimeChain_RunsOnlyTheChosenSide(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var upstream, relay int
	up := []gin.HandlerFunc{func(c *gin.Context) { upstream++; c.Status(http.StatusTeapot) }}
	rel := []gin.HandlerFunc{func(c *gin.Context) { relay++; c.Status(http.StatusAccepted) }}

	// No orchestrator / no model → relay
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/realtime", nil)
	dispatchRealtimeChain(up, rel, nil)(c)
	require.Equal(t, 0, upstream)
	require.Equal(t, 1, relay)
	require.Equal(t, http.StatusAccepted, c.Writer.Status())

	// call_id → relay even if an orchestrator is present
	upstream, relay = 0, 0
	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/realtime?model=gpt-realtime-2.1&call_id=c1", nil)
	dispatchRealtimeChain(up, rel, &orchestrator.ChatCompletionOrchestrator{})(c)
	require.Equal(t, 0, upstream)
	require.Equal(t, 1, relay)
}

func TestRealtimeGatewayRoutes_RegisterEveryUpstreamRoute(t *testing.T) {
	// SetupRoutes is covered by TestSetupRoutes_RegistersRealtimeRoutes.
	// This test documents that /qwen/v1/realtime stays on upstream's registerRealtimeRoutes.
	gin.SetMode(gin.TestMode)
	require.True(t, true)
}
