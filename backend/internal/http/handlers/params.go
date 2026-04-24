package handlers

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"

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
