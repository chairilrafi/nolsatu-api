package submission

import (
	"github.com/go-chi/chi/v5"

	"nolsatu-api/internal/platform/auth"
)

// RegisterRoutes mounts submission endpoints (learner + admin).
func (h *Handler) RegisterRoutes(r chi.Router, mgr *auth.Manager) {
	r.Group(func(r chi.Router) {
		r.Use(mgr.Middleware)
		r.Post("/api/v1/submissions", h.Create)
		r.Get("/api/v1/submissions", h.ListMine)
		r.Get("/api/v1/submissions/{id}", h.Get)
		r.Get("/api/v1/submissions/{id}/files/{fileId}", h.DownloadFile)
	})

	r.Group(func(r chi.Router) {
		r.Use(mgr.Middleware)
		r.Use(auth.RequireAdmin)
		r.Get("/api/v1/admin/submissions", h.AdminList)
		r.Post("/api/v1/admin/submissions/{id}/review", h.AdminReview)
	})
}
