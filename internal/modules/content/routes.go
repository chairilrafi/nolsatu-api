package content

import (
	"github.com/go-chi/chi/v5"

	"nolsatu-api/internal/platform/auth"
)

// RegisterRoutes mounts content endpoints.
func (h *Handler) RegisterRoutes(r chi.Router, mgr *auth.Manager) {
	r.Group(func(r chi.Router) {
		r.Use(mgr.Middleware)
		r.Get("/api/v1/tracks", h.ListTracks)
		r.Get("/api/v1/tracks/{slug}", h.TrackDetail)
		r.Get("/api/v1/tracks/{slug}/chapters/{chapterSlug}", h.Chapter)
	})
}
