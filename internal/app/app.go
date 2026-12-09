package app

import (
	"context"

	"boilerplate/internal/config"
	"boilerplate/internal/modules/auth"
	"boilerplate/internal/modules/health"
	"boilerplate/internal/modules/user"
	"boilerplate/internal/platform/database"
	"boilerplate/internal/platform/token"
	"boilerplate/internal/transport/http/middleware"
	"boilerplate/internal/transport/http/router"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httprate"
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

	r := router.New(cfg.HTTP)

	health.NewModule(db, cfg.DB.PingTimeout).Routes(r)

	registerAPIRoutes(r, db, cfg)

	return &App{
		context: ctx,
		router:  r,
		config:  cfg.HTTP,
		db:      db,
	}, nil
}

func registerAPIRoutes(r chi.Router, db *bun.DB, cfg config.Config) {
	tokens := token.NewService(db, cfg.Auth.JWTSecret, cfg.Auth.TokenTTL)
	authGuard := middleware.Auth(tokens)

	limits := cfg.RateLimit

	loginIP := httprate.NewRateLimiter(limits.LoginIP, limits.Window)
	loginEmail := httprate.NewRateLimiter(limits.LoginEmail, limits.Window)
	registrationIP := httprate.NewRateLimiter(limits.RegistrationIP, limits.Window)

	userModule := user.NewModule(db, registrationIP)
	authModule := auth.NewModule(userModule.Service, tokens, loginIP, loginEmail)

	router.MountAPI(r, cfg.HTTP, limits, func(api chi.Router) {
		authModule.Routes(api, authGuard)
		userModule.Routes(api, authGuard)
	})
}
