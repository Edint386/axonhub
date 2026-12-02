package server

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/looplj/axonhub/internal/ent/request"
	"github.com/looplj/axonhub/internal/server/api"
	"github.com/looplj/axonhub/internal/server/middleware"
	"github.com/looplj/axonhub/internal/server/orchestrator"
	rtrelay "github.com/looplj/axonhub/internal/server/realtime/relay"
)

// registerRealtimeRelayRoutes mounts the OpenAI Realtime API relay (custom / fork feature).
//
// It is called from SetupRoutes next to registerCodexRoutes. The handler is built here from
// the chat orchestrator and the shared services so that no upstream fx wiring changes; the
// /codex mirror duplicates the Codex middleware list because registerCodexRoutes keeps it in
// a local variable.
func registerRealtimeRelayRoutes(server *Server, handlers Handlers, services Services) {
	registerRealtimeRelayRoutesShared(server, handlers, services, nil)
}

// registerRealtimeRelayRoutesShared is registerRealtimeRelayRoutes for SetupRoutes: GET routes
// that also belong to upstream's gateway are offered to mountShared (the dispatcher) instead
// of being registered twice.
func registerRealtimeRelayRoutesShared(server *Server, handlers Handlers, services Services, shared map[string][]gin.HandlerFunc) map[string]bool {
	if handlers.OpenAI == nil {
		return nil
	}

	// Any chat-family orchestrator works: realtime only borrows its selection chain, services,
	// limiter and rate-limit tracker.
	var orch *orchestrator.ChatCompletionOrchestrator

	for _, h := range []*api.ChatCompletionHandlers{handlers.OpenAI.ChatCompletionHandlers, handlers.OpenAI.ResponseCompletionHandlers} {
		if h != nil && h.ChatCompletionOrchestrator != nil {
			orch = h.ChatCompletionOrchestrator
			break
		}
	}

	if orch == nil {
		return nil
	}

	relay := rtrelay.NewRelay(rtrelay.LoadConfig(), orch, rtrelay.Services{
		Request: orch.RequestService,
		Usage:   orch.UsageLogService,
		Quota:   orch.QuotaService,
		Channel: orch.ChannelService,
		Auth:    services.AuthService,
		System:  services.SystemService,
	})

	// Server.Shutdown waits for this relay's live sessions before fx closes the database.
	registerRealtimeDrainer(relay.Drain)

	rt := api.NewRealtimeRelayHandlers(relay, orch, server.Config.CORS.Enabled, server.Config.CORS.AllowedOrigins)

	// /v1 surface: the same middleware stack as the Responses WebSocket route, plus the
	// browser subprotocol lifter in front of the API-key middleware.
	wsMiddlewares := []gin.HandlerFunc{
		middleware.WithIPBlocklist(services.SystemService),
		middleware.WithRealtimeSubprotocolAuth(),
		middleware.WithAPIKeyConfig(services.AuthService, nil),
		middleware.WithServerPluginMiddleware(services.PluginManager),
		middleware.WithSource(request.SourceAPI),
		middleware.WithRealtimeResponseHeaders(services.RequestService),
		middleware.WithThread(server.Config.Trace, services.ThreadService),
		middleware.WithTrace(server.Config.Trace, services.TraceService),
	}

	httpMiddlewares := append([]gin.HandlerFunc{realtimeBodyLimit(relay.Config.CallBodyLimit)}, wsMiddlewares...)
	httpMiddlewares = append(httpMiddlewares, middleware.WithTimeout(server.Config.LLMRequestTimeout))

	used := map[string]bool{}
	mountShared := func(path string, relayChain []gin.HandlerFunc) bool {
		if shared == nil {
			return false
		}
		upstreamChain, ok := shared[path]
		if !ok {
			return false
		}
		used[path] = true
		registerDispatchedRealtimeRoute(server, path, upstreamChain, relayChain, orch)
		return true
	}

	mountRealtime(server, "/v1", rt, wsMiddlewares, httpMiddlewares, mountShared)

	// /codex mirror for clients whose base_url ends in /codex (gated like the Codex surface).
	if handlers.CodexCompatibility != nil {
		codexWS := []gin.HandlerFunc{
			middleware.WithIPBlocklist(services.SystemService),
			handlers.CodexCompatibility.Enabled,
			middleware.WithRealtimeSubprotocolAuth(),
			middleware.WithStrictAPIKeyConfig(services.AuthService, nil),
			middleware.WithServerPluginMiddleware(services.PluginManager),
			middleware.WithSource(request.SourceAPI),
			middleware.WithRealtimeResponseHeaders(services.RequestService),
			middleware.WithThread(server.Config.Trace, services.ThreadService),
			middleware.WithTrace(server.Config.Trace, services.TraceService),
		}

		codexHTTP := append([]gin.HandlerFunc{realtimeBodyLimit(relay.Config.CallBodyLimit)}, codexWS...)
		codexHTTP = append(codexHTTP, middleware.WithTimeout(server.Config.LLMRequestTimeout))

		mountRealtime(server, "/codex", rt, codexWS, codexHTTP, mountShared)
	}

	return used
}

// mountRealtime mounts the relay surface under prefix. When mountShared is set it is offered
// the GET /realtime and /realtime/translations chains so the gateway dispatcher can own those
// paths; a true return means the dispatcher registered them.
func mountRealtime(server *Server, prefix string, rt *api.RealtimeRelayHandlers, wsMiddlewares, httpMiddlewares []gin.HandlerFunc, mountShared func(path string, relayChain []gin.HandlerFunc) bool) {
	ws := server.Group(prefix, wsMiddlewares...)
	sessionChain := append(append([]gin.HandlerFunc{}, wsMiddlewares...), rt.Session(prefix))
	translationChain := append(append([]gin.HandlerFunc{}, wsMiddlewares...), rt.TranslationSession())
	if mountShared == nil || !mountShared(prefix+"/realtime", sessionChain) {
		ws.GET("/realtime", rt.Session(prefix))
	}
	if mountShared == nil || !mountShared(prefix+"/realtime/translations", translationChain) {
		ws.GET("/realtime/translations", rt.TranslationSession())
	}
	ws.GET("/live/:call_id", rt.Sideband(prefix))
	ws.GET("/live", rt.NotSupported("the GPT-Live websocket transport requires an OpenAI API key on the client; use the WebRTC transport"))

	h := server.Group(prefix, httpMiddlewares...)
	h.POST("/live", rt.CreateCall(prefix))
	h.POST("/realtime/calls", rt.CreateCall(prefix))
	h.POST("/realtime/calls/:call_id/hangup", rt.Hangup(prefix))
	h.POST("/realtime/calls/:call_id/accept", rt.NotSupported("SIP calls are not created through the gateway"))
	h.POST("/realtime/calls/:call_id/reject", rt.NotSupported("SIP calls are not created through the gateway"))
	h.POST("/realtime/calls/:call_id/refer", rt.NotSupported("SIP calls are not created through the gateway"))
	h.POST("/realtime/client_secrets", rt.NotSupported("ephemeral client secrets would bypass gateway metering"))
	h.POST("/realtime/sessions", rt.NotSupported("the beta sessions endpoint was removed by OpenAI"))
	h.POST("/realtime/transcription_sessions", rt.NotSupported("the beta sessions endpoint was removed by OpenAI"))
	h.POST("/realtime/translations/calls", rt.NotSupported("translation calls (WebRTC) are not relayed; use the WebSocket translation endpoint"))
	h.POST("/realtime/translations/client_secrets", rt.NotSupported("ephemeral client secrets would bypass gateway metering"))
}

// realtimeBodyLimit caps call-create bodies before any middleware reads them.
func realtimeBodyLimit(limit int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body != nil && limit > 0 {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		}

		c.Next()
	}
}
