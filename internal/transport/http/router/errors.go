package router

import (
	"net/http"
	"strings"

	"boilerplate/internal/transport/http/response"

	"github.com/go-chi/chi/v5"
)

func registerRouteErrorHandlers(r *chi.Mux) {
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		response.Error(w, http.StatusNotFound, "Маршрут не найден")
	})

	r.MethodNotAllowed(func(w http.ResponseWriter, req *http.Request) {
		// Match from the root using the same path as chi after StripSlashes.
		path := req.URL.Path

		if trimmed, ok := strings.CutSuffix(path, "/"); ok && trimmed != "" {
			path = trimmed
		} else if req.URL.RawPath != "" {
			path = req.URL.RawPath
		}

		// chi sets Allow only in its default 405 handler.
		for _, method := range []string{
			http.MethodConnect, http.MethodDelete, http.MethodGet, http.MethodHead,
			http.MethodOptions, http.MethodPatch, http.MethodPost, http.MethodPut, http.MethodTrace,
		} {
			if r.Match(chi.NewRouteContext(), method, path) {
				w.Header().Add("Allow", method)
			}
		}

		response.Error(w, http.StatusMethodNotAllowed, "Метод не поддерживается")
	})
}
