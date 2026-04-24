package handlers

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gabrieldomanowski/dependency-dashboard/backend/internal/dependencies"
	"github.com/go-chi/chi/v5"
)

// ValidationError is returned when query/path/body input fails spec validation.
// It surfaces as HTTP 400 + code "validation_error" via WriteServiceError.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

func newValidation(field, format string, args ...any) *ValidationError {
	return &ValidationError{Field: field, Message: fmt.Sprintf(format, args...)}
}

// QuerySystem reads the `type` query param (deps.dev ecosystem). If empty,
// returns the supplied default. Rejects values over 32 chars.
func QuerySystem(r *http.Request, defaultSystem string) (string, error) {
	raw := strings.TrimSpace(r.URL.Query().Get("type"))
	if raw == "" {
		return defaultSystem, nil
	}
	if len(raw) > 32 {
		return "", newValidation("type", "type must be at most 32 characters")
	}
	return raw, nil
}

// QueryName reads and validates the `name` query param (required).
func QueryName(r *http.Request) (string, error) {
	raw := strings.TrimSpace(r.URL.Query().Get("name"))
	if raw == "" {
		return "", newValidation("name", "name is required")
	}
	if len(raw) > 200 {
		return "", newValidation("name", "name must be at most 200 characters")
	}
	return raw, nil
}

// QueryVersion reads and validates the optional `version` query param.
func QueryVersion(r *http.Request) (*string, error) {
	raw := strings.TrimSpace(r.URL.Query().Get("version"))
	if raw == "" {
		return nil, nil
	}
	if len(raw) > 100 {
		return nil, newValidation("version", "version must be at most 100 characters")
	}
	return &raw, nil
}

func PathName(r *http.Request) (string, error) {
	name := chi.URLParam(r, "name")
	if name == "" {
		return "", newValidation("name", "name is required")
	}
	if len(name) > 200 {
		return "", newValidation("name", "name must be at most 200 characters")
	}
	return name, nil
}

func PathVersion(r *http.Request) (string, error) {
	version := chi.URLParam(r, "version")
	if version == "" {
		return "", newValidation("version", "version is required")
	}
	if len(version) > 100 {
		return "", newValidation("version", "version must be at most 100 characters")
	}
	return version, nil
}

// ParseListFilter validates query parameters and returns the filter plus the
// echoed limit/offset to include in the list response envelope.
func ParseListFilter(q url.Values) (dependencies.ListFilter, int, int, error) {
	var f dependencies.ListFilter

	if raw := strings.TrimSpace(q.Get("type")); raw != "" {
		if len(raw) > 32 {
			return f, 0, 0, newValidation("type", "type must be at most 32 characters")
		}
		f.System = &raw
	}

	if raw := q.Get("name"); raw != "" {
		if len(raw) > 200 {
			return f, 0, 0, newValidation("name", "name must be at most 200 characters")
		}
		f.Name = &raw
	}

	if raw := q.Get("min_openssf_score"); raw != "" {
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return f, 0, 0, newValidation("min_openssf_score", "min_openssf_score must be a number")
		}
		if v < 0 || v > 10 {
			return f, 0, 0, newValidation("min_openssf_score", "min_openssf_score must be between 0 and 10")
		}
		f.MinOpenSSFScore = &v
	}

	limit := 50
	if raw := q.Get("limit"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return f, 0, 0, newValidation("limit", "limit must be an integer")
		}
		if v < 1 || v > 200 {
			return f, 0, 0, newValidation("limit", "limit must be between 1 and 200")
		}
		limit = v
	}
	f.Limit = limit

	offset := 0
	if raw := q.Get("offset"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return f, 0, 0, newValidation("offset", "offset must be an integer")
		}
		if v < 0 {
			return f, 0, 0, newValidation("offset", "offset must be non-negative")
		}
		offset = v
	}
	f.Offset = offset

	return f, limit, offset, nil
}
