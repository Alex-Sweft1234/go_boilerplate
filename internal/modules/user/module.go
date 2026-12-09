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
	const prefix = "/user"

	router.Post(prefix, m.controller.createUser)

	router.Group(func(protected chi.Router) {
		protected.Use(authGuard)

		protected.Get(prefix, m.controller.getUser)
		protected.Patch(prefix, m.controller.updateUser)
	})
}
