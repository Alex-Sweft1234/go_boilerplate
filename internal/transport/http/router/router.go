package router

import (
	"boilerplate/internal/config"
	"boilerplate/internal/transport/http/middleware"

	"github.com/go-chi/chi/v5"
	chi_middleware "github.com/go-chi/chi/v5/middleware"
)

// New creates the root HTTP router with shared middleware and route error handlers.
func New(cfg config.HTTP) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.RequestLog)
	r.Use(chi_middleware.Recoverer)
	r.Use(chi_middleware.StripSlashes)
	r.Use(chi_middleware.ClientIPFromRemoteAddr)

	if len(cfg.TrustedProxies) > 0 {
		r.Use(chi_middleware.ClientIPFromXFF(cfg.TrustedProxies...))
	}

	registerRouteErrorHandlers(r)

	return r
}

// MountAPI registers routes under /api with the shared API middleware.
func MountAPI(r chi.Router, cfg config.HTTP, limits config.RateLimit, routes func(chi.Router)) {
	r.Route("/api", func(api chi.Router) {
		api.Use(middleware.CORS(cfg.FrontendOrigins))
		api.Use(middleware.RateLimitByIP(limits.Requests, limits.Window))
		api.Use(middleware.RequestLimits(cfg.RequestTimeout, cfg.MaxBodyBytes))

		routes(api)
	})
}
