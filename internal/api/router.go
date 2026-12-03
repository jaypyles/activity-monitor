package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jaypyles/activity-monitor/internal/service"
)

// NewRouter returns the combined REST API and optional MCP HTTP handler.
func NewRouter(svc *service.DeliveryService, mcpPath string, mcpHandler http.Handler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	h := NewDeliveryHandler(svc)

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/deliveries", func(r chi.Router) {
			r.Get("/", h.list)
			r.Post("/", h.send)
			r.Get("/{id}", h.get)
			r.Post("/{id}/resend", h.resend)
			r.Delete("/{id}", h.delete)
		})
	})

	if mcpHandler != nil && mcpPath != "" {
		r.Handle(mcpPath, mcpHandler)
		r.Handle(mcpPath+"/", mcpHandler)
	}

	return r
}