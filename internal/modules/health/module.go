package health

import (
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/uptrace/bun"
)

type Module struct {
	controller *Controller
}

func NewModule(db *bun.DB, pingTimeout time.Duration) *Module {
	svc := NewService(db, pingTimeout)
	ctrl := NewController(svc)

	return &Module{
		controller: ctrl,
	}
}

func (m *Module) Routes(r chi.Router) {
	const prefix = "/health"

	r.Route(prefix, func(r chi.Router) {
		r.Get("/live", m.controller.getHealthLive)
		r.Get("/ready", m.controller.getHealthReady)
	})
}
