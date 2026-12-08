package app

import (
	"context"

	"boilerplate/internal/config"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type App struct {
	context context.Context
	router  *chi.Mux
	config  config.HTTP
}

func New(ctx context.Context, cfg config.Config) (*App, error) {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	return &App{
		context: ctx,
		router:  r,
		config:  cfg.HTTP,
	}, nil
}
