package request

import (
	"net/http"

	chi_middleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
)

// ClientIP returns the IP bucket set from the connection address by chi.
func ClientIP(r *http.Request) string {
	return httprate.CanonicalizeIP(chi_middleware.GetClientIP(r.Context()))
}
