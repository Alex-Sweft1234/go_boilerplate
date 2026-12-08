package request

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"boilerplate/internal/transport/http/response"
)

// DecodeJSON writes an error response and returns false if decoding fails.
func DecodeJSON(w http.ResponseWriter, r *http.Request, value any) bool {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	err := decoder.Decode(value)

	if err == nil {
		var extra any

		err = decoder.Decode(&extra)

		if errors.Is(err, io.EOF) {
			return true
		}

		if err == nil {
			err = errors.New("Тело запроса должно содержать один JSON-объект")
		}
	}

	var maxBytesErr *http.MaxBytesError

	switch {
	case errors.As(err, &maxBytesErr):
		response.Error(w, http.StatusRequestEntityTooLarge, "Тело запроса слишком большое")
	case errors.Is(err, io.EOF):
		response.Error(w, http.StatusBadRequest, "Тело запроса пустое")
	default:
		response.Error(w, http.StatusBadRequest, "Некорректное тело запроса: "+err.Error())
	}

	return false
}
