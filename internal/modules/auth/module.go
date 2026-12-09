package auth

import (
	"net/http"

	"boilerplate/internal/modules/user"
	"boilerplate/internal/platform/token"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httprate"
)

type Module struct {
	controller *Controller
}

func NewModule(users *user.Service, tokens *token.Service, loginByIP, loginByMail *httprate.RateLimiter) *Module {
	service := NewService(users, tokens)
	return &Module{controller: NewController(service, loginByIP, loginByMail)}
}

func (m *Module) Routes(router chi.Router, authGuard func(http.Handler) http.Handler) {
	router.Post("/auth/login", m.controller.login)
	router.With(authGuard).Post("/auth/logout", m.controller.logout)
}
