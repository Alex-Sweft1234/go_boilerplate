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

	"github.com/go-chi/chi/v5"
	chi_middleware "github.com/go-chi/chi/v5/middleware"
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

	router := createRouter(db, cfg)

	return &App{
		context: ctx,
		router:  router,
		config:  cfg.HTTP,
		db:      db,
	}, nil
}

func createRouter(db *bun.DB, cfg config.Config) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.RequestLog)
	r.Use(chi_middleware.Recoverer)
	r.Use(chi_middleware.StripSlashes)
	r.Use(chi_middleware.ClientIPFromRemoteAddr)

	if len(cfg.HTTP.TrustedProxies) > 0 {
		r.Use(chi_middleware.ClientIPFromXFF(cfg.HTTP.TrustedProxies...))
	}

	healthModule := health.NewModule(db, cfg.DB.PingTimeout)

	healthModule.Routes(r)

	mountAccounts(r, db, cfg)

	return r
}

func mountAccounts(router chi.Router, db *bun.DB, cfg config.Config) {
	tokens := token.NewService(db, cfg.Auth.JWTSecret, cfg.Auth.TokenTTL)
	authGuard := middleware.Auth(tokens)

	limits := cfg.RateLimit

	loginIP := httprate.NewRateLimiter(limits.LoginIP, limits.Window)
	loginEmail := httprate.NewRateLimiter(limits.LoginEmail, limits.Window)
	registrationIP := httprate.NewRateLimiter(limits.RegistrationIP, limits.Window)

	userModule := user.NewModule(db, registrationIP)
	authModule := auth.NewModule(userModule.Service, tokens, loginIP, loginEmail)

	router.Route("/api", func(api chi.Router) {
		https := cfg.HTTP

		api.Use(middleware.CORS(https.FrontendOrigins))
		api.Use(middleware.RateLimitByIP(limits.Requests, limits.Window))
		api.Use(middleware.RequestLimits(https.RequestTimeout, https.MaxBodyBytes))

		authModule.Routes(api, authGuard)
		userModule.Routes(api, authGuard)
	})
}
