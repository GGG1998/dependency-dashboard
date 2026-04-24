package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/gabrieldomanowski/dependency-dashboard/backend/internal/dependencies"
	"github.com/go-chi/chi/v5"
)

type DependenciesHandler struct {
	svc *dependencies.Service
}

func NewDependenciesHandler(svc *dependencies.Service) *DependenciesHandler {
	return &DependenciesHandler{svc: svc}
}

// Mount attaches every dependency route at "/dependencies" on the given router.
func (h *DependenciesHandler) Mount(r chi.Router) {
	r.Route("/dependencies", func(r chi.Router) {
		r.Get("/", h.list)
		r.Post("/", h.create)
		r.Get("/lookup", h.lookup)
		r.Route("/package/{name}", func(r chi.Router) {
			r.Get("/", h.getPackage)
			r.Delete("/", h.deletePackage)
			r.Route("/version/{version}", func(r chi.Router) {
				r.Get("/", h.getVersion)
				r.Delete("/", h.deleteVersion)
			})
		})
	})
}

type createRequest struct {
	Type    string  `json:"type,omitempty"`
	Name    string  `json:"name"`
	Version *string `json:"version,omitempty"`
}

type listResponse struct {
	Items  []dependencies.Dependency `json:"items"`
	Total  int                       `json:"total"`
	Limit  int                       `json:"limit"`
	Offset int                       `json:"offset"`
}

func (h *DependenciesHandler) list(w http.ResponseWriter, r *http.Request) {
	filter, limit, offset, err := ParseListFilter(r.URL.Query())
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	items, total, err := h.svc.List(r.Context(), filter)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, listResponse{Items: items, Total: total, Limit: limit, Offset: offset})
}

func (h *DependenciesHandler) create(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<16))
	if err != nil {
		WriteError(w, http.StatusBadRequest, "validation_error", "could not read request body", nil)
		return
	}
	var req createRequest
	if len(body) == 0 {
		WriteError(w, http.StatusBadRequest, "validation_error", "request body is required", nil)
		return
	}
	if err := json.Unmarshal(body, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "validation_error", "invalid JSON body", nil)
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		WriteServiceError(w, newValidation("name", "name is required"))
		return
	}
	if len(name) > 200 {
		WriteServiceError(w, newValidation("name", "name must be at most 200 characters"))
		return
	}
	if req.Version != nil {
		v := strings.TrimSpace(*req.Version)
		if v == "" || len(v) > 100 {
			WriteServiceError(w, newValidation("version", "version must be 1..100 characters"))
			return
		}
		req.Version = &v
	}

	system := strings.TrimSpace(req.Type)
	if system == "" {
		var err error
		system, err = QuerySystem(r, h.svc.DefaultSystem())
		if err != nil {
			WriteServiceError(w, err)
			return
		}
	} else if len(system) > 32 {
		WriteServiceError(w, newValidation("type", "type must be at most 32 characters"))
		return
	}

	dep, err := h.svc.Create(r.Context(), system, name, req.Version)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, dep)
}

func (h *DependenciesHandler) lookup(w http.ResponseWriter, r *http.Request) {
	system, err := QuerySystem(r, h.svc.DefaultSystem())
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	if system == "" {
		WriteServiceError(w, newValidation("type", "type is required"))
		return
	}
	name, err := QueryName(r)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	version, err := QueryVersion(r)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	dep, stale, err := h.svc.Lookup(r.Context(), system, name, version)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	if stale {
		w.Header().Set("X-Stale", "true")
	}
	WriteJSON(w, http.StatusOK, dep)
}

func (h *DependenciesHandler) getPackage(w http.ResponseWriter, r *http.Request) {
	h.handleGet(w, r, false)
}

func (h *DependenciesHandler) getVersion(w http.ResponseWriter, r *http.Request) {
	h.handleGet(w, r, true)
}

func (h *DependenciesHandler) handleGet(w http.ResponseWriter, r *http.Request, withVersion bool) {
	name, err := PathName(r)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	var version *string
	if withVersion {
		v, err := PathVersion(r)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		version = &v
	}
	system, err := QuerySystem(r, h.svc.DefaultSystem())
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	dep, stale, err := h.svc.Get(r.Context(), system, name, version)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	if stale {
		w.Header().Set("X-Stale", "true")
	}
	WriteJSON(w, http.StatusOK, dep)
}

func (h *DependenciesHandler) deletePackage(w http.ResponseWriter, r *http.Request) {
	h.handleDelete(w, r, false)
}

func (h *DependenciesHandler) deleteVersion(w http.ResponseWriter, r *http.Request) {
	h.handleDelete(w, r, true)
}

func (h *DependenciesHandler) handleDelete(w http.ResponseWriter, r *http.Request, withVersion bool) {
	name, err := PathName(r)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	var version *string
	if withVersion {
		v, err := PathVersion(r)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		version = &v
	}
	system, err := QuerySystem(r, h.svc.DefaultSystem())
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	if err := h.svc.Delete(r.Context(), system, name, version); err != nil {
		WriteServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
