// Package handlers contains the HTTP adapters that wrap the domain services.
package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gabrieldomanowski/dependency-dashboard/backend/internal/dependencies"
	"github.com/gabrieldomanowski/dependency-dashboard/backend/internal/depsdev"
)

// ErrorBody is the wire shape for every non-2xx response (per docs/openapi.yaml).
type ErrorBody struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

func WriteJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if body == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(body)
}

func WriteError(w http.ResponseWriter, status int, code, msg string, details map[string]any) {
	WriteJSON(w, status, ErrorBody{Code: code, Message: msg, Details: details})
}

// WriteServiceError maps a service/domain error to the right HTTP envelope.
func WriteServiceError(w http.ResponseWriter, err error) {
	var ve *ValidationError
	switch {
	case errors.As(err, &ve):
		WriteError(w, http.StatusBadRequest, "validation_error", ve.Message, map[string]any{"field": ve.Field})
	case errors.Is(err, dependencies.ErrNotFound), errors.Is(err, depsdev.ErrPackageNotFound):
		WriteError(w, http.StatusNotFound, "not_found", err.Error(), nil)
	case errors.Is(err, dependencies.ErrConflict):
		WriteError(w, http.StatusConflict, "conflict", err.Error(), nil)
	case errors.Is(err, depsdev.ErrUpstream):
		WriteError(w, http.StatusBadGateway, "upstream_error", err.Error(), nil)
	default:
		WriteError(w, http.StatusInternalServerError, "internal_error", err.Error(), nil)
	}
}
