package useradmin

import (
	"github.com/go-chi/chi/v5"

	"nolsatu-api/internal/platform/auth"
)

// RegisterRoutes mounts admin user endpoints.
func (h *Handler) RegisterRoutes(r chi.Router, mgr *auth.Manager) {
	r.Group(func(r chi.Router) {
		r.Use(mgr.Middleware)
		r.Use(auth.RequireAdmin)
		r.Get("/api/v1/admin/users", h.List)
		r.Patch("/api/v1/admin/users/{id}", h.Update)
	})
}
