package feedback

import (
	"github.com/go-chi/chi/v5"

	"nolsatu-api/internal/platform/auth"
)

// RegisterRoutes mounts the public submit endpoint plus the admin inbox.
func (h *Handler) RegisterRoutes(r chi.Router, mgr *auth.Manager) {
	// Public. Optional auth: when a token is present the middleware fills in the
	// principal so the message can be linked to an account.
	r.Group(func(r chi.Router) {
		r.Use(mgr.OptionalMiddleware)
		r.Post("/api/v1/feedback", h.Create)
	})

	r.Group(func(r chi.Router) {
		r.Use(mgr.Middleware)
		r.Use(auth.RequireAdmin)
		r.Get("/api/v1/admin/feedback", h.List)
		r.Patch("/api/v1/admin/feedback/{id}", h.UpdateStatus)
		r.Delete("/api/v1/admin/feedback/{id}", h.Delete)
	})
}
