package response

import (
	"encoding/json"
	"net/http"
)

type successBody struct {
	Data    any    `json:"data"`
	Message string `json:"message"`
	Status  int    `json:"status"`
}

type errorBody struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
}

func Success(w http.ResponseWriter, status int, message string, data any) {
	JSON(w, status, successBody{
		Data:    data,
		Message: message,
		Status:  status,
	})
}

func Error(w http.ResponseWriter, status int, message string) {
	JSON(w, status, errorBody{
		Message: message,
		Status:  status,
	})
}

func JSON(w http.ResponseWriter, status int, value any) {
	body, err := json.Marshal(value)

	if err != nil {
		status = http.StatusInternalServerError

		body, _ = json.Marshal(errorBody{
			Message: "Внутренняя ошибка сервера",
			Status:  status,
		})
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	w.Write(append(body, '\n'))
}
