package app

import (
	"context"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type App struct {
	context context.Context
	router  *chi.Mux
}

func New(ctx context.Context) (*App, error) {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	return &App{
		context: ctx,
		router:  r,
	}, nil
}
