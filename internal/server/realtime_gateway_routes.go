package server

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/looplj/axonhub/internal/ent/request"
	"github.com/looplj/axonhub/internal/server/api"
	"github.com/looplj/axonhub/internal/server/middleware"
	"github.com/looplj/axonhub/internal/server/orchestrator"
)

// registerRealtimeGatewayRoutes installs upstream's Realtime gateway together with the custom
// relay. The two stacks share GET /v1/realtime and GET /v1/realtime/translations. Gin allows one
// handler chain per route, so registerRealtimeGatewayRoutes captures upstream's chain from
// upstream's own registerRealtimeRoutes on a scratch engine (keeping that chain authoritative)
// and dispatches each request to one side.
//
// registerRealtimeGatewayRoutes replaces upstream's registerRealtimeRoutes(realtimeGroup, ...)
// call in SetupRoutes.
func registerRealtimeGatewayRoutes(server *Server, upstreamGroup *gin.RouterGroup, handlers Handlers, services Services) {
	upstream := captureUpstreamRealtimeChains(server, handlers, services)
	_ = registerRealtimeRelayRoutesShared(server, handlers, services, upstream)
	if handlers.Realtime == nil {
		return
	}
	// Upstream-only routes (for example /qwen/v1/realtime) stay on upstream's chain unchanged.
	scratch := gin.New()
	registerRealtimeRoutes(scratch.Group("/"), handlers.Realtime, server.Config.Realtime)
	for _, info := range scratch.Routes() {
		if info.Path == "/v1/realtime" || info.Path == "/v1/realtime/translations" {
			continue
		}
		upstreamGroup.Handle(info.Method, info.Path, info.HandlerFunc)
	}
}

func upstreamRealtimeMiddlewares(services Services) []gin.HandlerFunc {
	return []gin.HandlerFunc{
		api.RealtimeBoundary(),
		middleware.WithIPBlocklist(services.SystemService),
		middleware.WithStrictAPIKeyConfig(services.AuthService, &middleware.APIKeyConfig{Headers: []string{"Authorization"}, RequireBearer: true}),
		middleware.WithSource(request.SourceAPI),
	}
}

func captureUpstreamRealtimeChains(server *Server, handlers Handlers, services Services) map[string][]gin.HandlerFunc {
	out := map[string][]gin.HandlerFunc{}
	if handlers.Realtime == nil {
		return out
	}
	scratch := gin.New()
	registerRealtimeRoutes(scratch.Group("/"), handlers.Realtime, server.Config.Realtime)
	prefix := upstreamRealtimeMiddlewares(services)
	for _, info := range scratch.Routes() {
		if info.Method != http.MethodGet {
			continue
		}
		switch info.Path {
		case "/v1/realtime", "/v1/realtime/translations":
			chain := append(append([]gin.HandlerFunc{}, prefix...), info.HandlerFunc)
			out[info.Path] = chain
		}
	}
	return out
}

func registerDispatchedRealtimeRoute(server *Server, path string, upstreamChain, relayChain []gin.HandlerFunc, orch *orchestrator.ChatCompletionOrchestrator) {
	server.GET(path, dispatchRealtimeChain(upstreamChain, relayChain, orch))
}

// dispatchRealtimeChain runs exactly one of the two chains.
func dispatchRealtimeChain(upstreamChain, relayChain []gin.HandlerFunc, orch *orchestrator.ChatCompletionOrchestrator) gin.HandlerFunc {
	return func(c *gin.Context) {
		if realtimeGatewayDispatch(c.Request, orch) {
			runGinChain(c, upstreamChain)
			return
		}
		runGinChain(c, relayChain)
	}
}

func runGinChain(c *gin.Context, chain []gin.HandlerFunc) {
	for _, h := range chain {
		if c.IsAborted() {
			return
		}
		h(c)
	}
}

// realtimeGatewayDispatch reports whether the request should be served by upstream's gateway.
// The relay gets the request if any of these holds:
//   - it has a call_id or intent query,
//   - it has the OpenAI-Beta: realtime=v1 header,
//   - its Sec-WebSocket-Protocol contains openai-insecure-api-key.
//
// Otherwise the request goes upstream when RealtimeGatewayServes(model) holds. If nothing
// matches, or the model is empty, or the orchestrator is nil, it goes to the relay.
func realtimeGatewayDispatch(r *http.Request, orch *orchestrator.ChatCompletionOrchestrator) bool {
	if r == nil {
		return false
	}
	query := r.URL.Query()
	if query.Get("call_id") != "" || query.Get("intent") != "" {
		return false
	}
	if strings.EqualFold(strings.TrimSpace(r.Header.Get("OpenAI-Beta")), "realtime=v1") {
		return false
	}
	if strings.Contains(strings.ToLower(r.Header.Get("Sec-WebSocket-Protocol")), "openai-insecure-api-key.") {
		return false
	}
	if orch == nil {
		return false
	}
	return orch.RealtimeGatewayServes(r.Context(), strings.TrimSpace(query.Get("model")))
}
