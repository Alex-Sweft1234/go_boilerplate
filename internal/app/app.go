package app

import (
	"context"
	"net/http"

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

	r := chi.NewRouter()

	r.Use(chi_middleware.RequestID)
	r.Use(chi_middleware.Logger)
	r.Use(chi_middleware.Recoverer)
	r.Use(chi_middleware.StripSlashes)
	r.Use(chi_middleware.ClientIPFromRemoteAddr)
	r.Use(middleware.RateLimitByIP(cfg.RateLimit.Requests, cfg.RateLimit.Window))

	healthModule := health.NewModule(db, cfg.DB.PingTimeout)

	healthModule.Routes(r)

	mountAccounts(r, db, cfg)

	return &App{
		context: ctx,
		router:  r,
		config:  cfg.HTTP,
		db:      db,
	}, nil
}

func mountAccounts(router chi.Router, db *bun.DB, cfg config.Config) {
	tokens := token.NewService(db, cfg.Auth.JWTSecret, cfg.Auth.TokenTTL)
	authGuard := middleware.Auth(tokens)
	limits := cfg.RateLimit
	loginIP := httprate.NewRateLimiter(limits.LoginIP, limits.Window)
	loginEmail := httprate.NewRateLimiter(limits.LoginEmail, limits.Window)
	registrationIP := httprate.NewRateLimiter(limits.RegistrationIP, limits.Window)

	users := user.NewModule(db, registrationIP)
	authModule := auth.NewModule(users.Service, tokens, loginIP, loginEmail)

	router.Route("/api", func(api chi.Router) {
		api.Use(middleware.CORS(cfg.HTTP.FrontendOrigins))
		api.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				ctx, cancel := context.WithTimeout(r.Context(), cfg.HTTP.RequestTimeout)
				defer cancel()

				r.Body = http.MaxBytesReader(w, r.Body, cfg.HTTP.MaxBodyBytes)
				next.ServeHTTP(w, r.WithContext(ctx))
			})
		})

		authModule.Routes(api, authGuard)
		users.Routes(api, authGuard)
	})
}
