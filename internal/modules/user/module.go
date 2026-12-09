package user

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httprate"
	"github.com/uptrace/bun"
)

type Module struct {
	controller *Controller
	Service    *Service
}

func NewModule(db *bun.DB, registrationIP *httprate.RateLimiter) *Module {
	svc := NewService(NewRepository(db))
	ctrl := NewController(svc, registrationIP)

	return &Module{
		controller: ctrl,
		Service:    svc,
	}
}

func (m *Module) Routes(router chi.Router, authGuard func(http.Handler) http.Handler) {
	router.Post("/user", m.controller.createUser)

	router.Group(func(protected chi.Router) {
		protected.Use(authGuard)
		protected.Get("/user", m.controller.getUser)
		protected.Patch("/user", m.controller.updateUser)
	})
}
