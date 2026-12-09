package middleware

import (
	"net/http"
	"time"

	"boilerplate/internal/transport/http/request"

	"github.com/go-chi/httprate"
)

// RateLimitByIP использует IP из контекста запроса, установленный middleware chi.
func RateLimitByIP(requests int, window time.Duration) func(http.Handler) http.Handler {
	return httprate.LimitBy(requests, window, func(r *http.Request) (string, error) {
		return request.ClientIP(r), nil
	})
}
