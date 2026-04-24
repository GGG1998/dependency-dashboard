package http

import (
	"encoding/json"
	nethttp "net/http"

	"github.com/gabrieldomanowski/dependency-dashboard/backend/internal/dependencies"
	"github.com/gabrieldomanowski/dependency-dashboard/backend/internal/http/handlers"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func NewRouter(svc *dependencies.Service) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"X-Stale"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	deps := handlers.NewDependenciesHandler(svc)

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", func(w nethttp.ResponseWriter, _ *nethttp.Request) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
		})

		r.Route("/v1", func(r chi.Router) {
			deps.Mount(r)
		})
	})

	return r
}
