package middleware

import (
	"crypto/rand"
	"net/http"
	"time"

	"boilerplate/internal/platform/logging"

	"github.com/go-chi/chi/v5"
	chi_middleware "github.com/go-chi/chi/v5/middleware"
)

func RequestLog(next http.Handler) http.Handler {
	handler := chi_middleware.RequestLogger(requestLogFormatter{})(next)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := rand.Text()
		w.Header().Set("X-Request-ID", id)
		handler.ServeHTTP(w, r.WithContext(logging.WithRequestID(r.Context(), id)))
	})
}

type requestLogFormatter struct{}

func (requestLogFormatter) NewLogEntry(r *http.Request) chi_middleware.LogEntry {
	return requestLogEntry{request: r}
}

type requestLogEntry struct {
	request *http.Request
}

func (entry requestLogEntry) Write(status, _ int, _ http.Header, elapsed time.Duration, _ any) {
	ctx := entry.request.Context()

	if status == 0 {
		status = http.StatusOK
	}

	var route string

	if routeContext := chi.RouteContext(ctx); routeContext != nil {
		route = routeContext.RoutePattern()
	}

	logging.FromContext(ctx).Info("http_request",
		"method", entry.request.Method,
		"route", route,
		"status", status,
		"duration_ms", elapsed.Seconds()*1000,
	)
}

func (entry requestLogEntry) Panic(_ any, stack []byte) {
	logging.FromContext(entry.request.Context()).Error("http_panic", "stack", string(stack))
}
