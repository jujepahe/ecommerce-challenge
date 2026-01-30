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
		// No error response returned as it may be confusing for the user
		// (the resource was correctly created but he receives an error)
		slog.Error("Writting created response", "error", err)
	}
}

func OKResponse(w http.ResponseWriter, data any) {
	// Parse before writting head and status to avoid conflicts
	res, err := json.Marshal(data)
	if err != nil {
		ErrorResponseFromError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)

	if _, err := w.Write(res); err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

func ErrorResponseFromError(w http.ResponseWriter, err error) {
	var validErr catalog.ValidationError
	var notFoundErr catalog.ValidationError
	var alreadyExistsErr catalog.AlreadyExistsError

	switch {
	case errors.As(err, &validErr):
		ErrorResponse(w, http.StatusBadRequest, validErr.Error())
		return
	case errors.As(err, &notFoundErr):
		ErrorResponse(w, http.StatusNotFound, validErr.Error())
		return
	case errors.As(err, &alreadyExistsErr):
		ErrorResponse(w, http.StatusConflict, validErr.Error())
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
