package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
)

func CreatedResponse(w http.ResponseWriter) {
	w.WriteHeader(http.StatusCreated)

	if _, err := w.Write(nil); err != nil {
		slog.Error("Writting OK response", "error", err)
	}
}

func OKResponse(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("Writting OK response", "error", err)
	}
}

func ErrorResponseFromError(w http.ResponseWriter, err error) {
	var validError catalog.ValidationError

	switch {
	case errors.As(err, &validError):
		ErrorResponse(w, http.StatusBadRequest, validError.Error())
		return
	default:
		// this error should be monitorized and should trigger an alert
		slog.Error("An unexpected error ocurred", "error", err)
		ErrorResponse(w, http.StatusInternalServerError, "Internal server error")
		return
	}
}

func ErrorResponse(w http.ResponseWriter, status int, message string) {
	type errorResponse struct {
		Error string `json:"error"`
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(errorResponse{Error: message}); err != nil {
		slog.Error("Writting error response", "error", err)
	}
}
