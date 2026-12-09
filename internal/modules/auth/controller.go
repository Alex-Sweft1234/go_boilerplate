package auth

import (
	"errors"
	"net/http"

	"boilerplate/internal/platform/logging"
	"boilerplate/internal/transport/http/request"
	"boilerplate/internal/transport/http/response"

	"github.com/go-chi/httprate"
)

type Controller struct {
	service     *Service
	loginByIP   *httprate.RateLimiter
	loginByMail *httprate.RateLimiter
}

func NewController(service *Service, loginByIP, loginByMail *httprate.RateLimiter) *Controller {
	return &Controller{service: service, loginByIP: loginByIP, loginByMail: loginByMail}
}

func (c *Controller) login(w http.ResponseWriter, r *http.Request) {
	var dto LoginDTO

	if !request.DecodeJSON(w, r, &dto) {
		return
	}

	if err := dto.Validate(); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if c.loginByIP.OnLimit(w, r, request.ClientIP(r)) || c.loginByMail.OnLimit(w, r, dto.Email) {
		response.Error(w, http.StatusTooManyRequests, "Слишком много попыток входа, попробуйте позже")
		return
	}

	token, err := c.service.Login(r.Context(), dto)

	switch {
	case errors.Is(err, ErrInvalidCredentials):
		response.Error(w, http.StatusUnauthorized, "Неверный email или пароль")
	case err != nil:
		logging.FromContext(r.Context()).Error("login_failed", "error", err)
		response.Error(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
	default:
		response.Success(w, http.StatusOK, "Вход выполнен", token)
	}
}

func (c *Controller) logout(w http.ResponseWriter, r *http.Request) {
	session, ok := request.AuthSession(r.Context())
	if !ok {
		response.Error(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}
	if err := c.service.tokens.Revoke(r.Context(), session); err != nil {
		logging.FromContext(r.Context()).Error("logout_failed", "error", err)
		response.Error(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}
	response.Success(w, http.StatusOK, "Выход выполнен", nil)
}
