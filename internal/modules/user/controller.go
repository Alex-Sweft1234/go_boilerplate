package user

import (
	"errors"
	"net/http"

	"boilerplate/internal/platform/logging"
	"boilerplate/internal/transport/http/request"
	"boilerplate/internal/transport/http/response"

	"github.com/go-chi/httprate"
)

type Controller struct {
	service        *Service
	registrationIP *httprate.RateLimiter
}

func NewController(service *Service, registrationIP *httprate.RateLimiter) *Controller {
	return &Controller{service: service, registrationIP: registrationIP}
}

func (c *Controller) getUser(w http.ResponseWriter, r *http.Request) {
	id, ok := requestUserID(w, r, "get user")

	if !ok {
		return
	}

	user, err := c.service.GetUser(r.Context(), id)

	switch {
	case errors.Is(err, ErrNotFound):
		response.Error(w, http.StatusNotFound, "Пользователь не найден")
	case err != nil:
		logging.FromContext(r.Context()).Error("get_user_failed", "error", err)
		response.Error(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
	default:
		response.Success(w, http.StatusOK, "Информация о пользователе", user)
	}
}

func (c *Controller) createUser(w http.ResponseWriter, r *http.Request) {
	if c.registrationIP.OnLimit(w, r, request.ClientIP(r)) {
		response.Error(w, http.StatusTooManyRequests, "Слишком много попыток регистрации, попробуйте позже")
		return
	}

	var dto CreateUserDTO

	if !request.DecodeJSON(w, r, &dto) {
		return
	}

	if err := dto.Validate(); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	user, err := c.service.CreateUser(r.Context(), dto)

	switch {
	case errors.Is(err, ErrEmailTaken):
		response.Error(w, http.StatusConflict, "Пользователь с таким email уже существует")
	case err != nil:
		logging.FromContext(r.Context()).Error("create_user_failed", "error", err)
		response.Error(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
	default:
		response.Success(w, http.StatusCreated, "Пользователь создан", user)
	}
}

func (c *Controller) updateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := requestUserID(w, r, "update user")

	if !ok {
		return
	}

	var dto UpdateUserDTO

	if !request.DecodeJSON(w, r, &dto) {
		return
	}

	if err := dto.Validate(); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())

		return
	}

	user, err := c.service.UpdateUser(r.Context(), id, dto)

	switch {
	case errors.Is(err, ErrNotFound):
		response.Error(w, http.StatusNotFound, "Пользователь не найден")
	case errors.Is(err, ErrEmailTaken):
		response.Error(w, http.StatusConflict, "Пользователь с таким email уже существует")
	case err != nil:
		logging.FromContext(r.Context()).Error("update_user_failed", "error", err)
		response.Error(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
	default:
		response.Success(w, http.StatusOK, "Пользователь обновлён", user)
	}
}

func requestUserID(w http.ResponseWriter, r *http.Request, operation string) (int64, bool) {
	userID, ok := request.AuthUserID(r.Context())

	if !ok {
		logging.FromContext(r.Context()).Error("missing_user_id", "operation", operation)
		response.Error(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
	}

	return userID, ok
}
