package user

import (
	"net/http"

	"boilerplate/internal/modules/user/repository"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httprate"
	"github.com/uptrace/bun"
)

type Module struct {
	controller *Controller
	Service    *Service
}

func NewModule(db *bun.DB, registrationIP *httprate.RateLimiter) *Module {
	service := NewService(repository.New(db))
	return &Module{controller: NewController(service, registrationIP), Service: service}
}

func (m *Module) Routes(router chi.Router, authGuard func(http.Handler) http.Handler) {
	router.Post("/user", m.controller.createUser)
	router.Group(func(protected chi.Router) {
		protected.Use(authGuard)
		protected.Get("/user", m.controller.getUser)
		protected.Patch("/user", m.controller.updateUser)
	})
}
