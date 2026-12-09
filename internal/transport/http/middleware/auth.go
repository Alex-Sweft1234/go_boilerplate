package middleware

import (
	"errors"
	"net/http"
	"strings"

	"boilerplate/internal/platform/logging"
	"boilerplate/internal/platform/token"
	"boilerplate/internal/transport/http/request"
	"boilerplate/internal/transport/http/response"
)

func Auth(tokens *token.Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, ok := bearerToken(r.Header.Get("Authorization"))

			if !ok {
				unauthorized(w, "Отсутствует bearer-токен")
				return
			}

			session, err := tokens.Verify(r.Context(), raw)

			switch {
			case errors.Is(err, token.ErrInvalid):
				unauthorized(w, "Недействительный или истёкший токен")
			case err != nil:
				logging.FromContext(r.Context()).Error("verify_token_failed", "error", err)

				response.Error(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
			default:
				next.ServeHTTP(w, r.WithContext(request.WithAuthSession(r.Context(), session)))
			}
		})
	}
}

func bearerToken(header string) (string, bool) {
	scheme, raw, ok := strings.Cut(header, " ")

	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}

	raw = strings.TrimSpace(raw)

	return raw, raw != ""
}

func unauthorized(w http.ResponseWriter, message string) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	response.Error(w, http.StatusUnauthorized, message)
}
