package app

import (
	"context"

	"boilerplate/internal/config"
	"boilerplate/internal/modules/health"
	"boilerplate/internal/platform/database"
	"boilerplate/internal/transport/http/middleware"

	"github.com/go-chi/chi/v5"
	chi_middleware "github.com/go-chi/chi/v5/middleware"
	"github.com/uptrace/bun"
)

type App struct {
	context context.Context
	router  *chi.Mux
	config  config.HTTP
	db      *bun.DB
}

func New(ctx context.Context, cfg config.Config) (*App, error) {
	db, err := database.Open(ctx, cfg.DB)

	if err != nil {
		return nil, err
	}

	r := chi.NewRouter()

	r.Use(chi_middleware.RequestID)
	r.Use(chi_middleware.Logger)
	r.Use(chi_middleware.Recoverer)
	r.Use(chi_middleware.StripSlashes)
	r.Use(chi_middleware.ClientIPFromRemoteAddr)
	r.Use(middleware.RateLimitByIP(cfg.RateLimit.Requests, cfg.RateLimit.Window))

	healthModule := health.NewModule(db, cfg.DB.PingTimeout)

	healthModule.Routes(r)

	api := chi.NewRouter()

	r.Mount("/api", api)

	return &App{
		context: ctx,
		router:  r,
		config:  cfg.HTTP,
		db:      db,
	}, nil
}
