package health

import (
	"net/http"

	"boilerplate/internal/transport/http/response"
)

type Controller struct {
	service *Service
}

func NewController(service *Service) *Controller {
	return &Controller{
		service: service,
	}
}

func (c *Controller) getHealthLive(w http.ResponseWriter, _ *http.Request) {
	response.JSON(w, http.StatusOK, map[string]int{"status": http.StatusOK})
}

func (c *Controller) getHealthReady(w http.ResponseWriter, r *http.Request) {
	status := http.StatusOK

	if err := c.service.Ready(r.Context()); err != nil {
		status = http.StatusServiceUnavailable
	}

	response.JSON(w, status, map[string]int{"status": status})
}
