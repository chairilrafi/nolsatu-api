package auth

import (
	"github.com/go-chi/chi/v5"

	"nolsatu-api/internal/platform/auth"
)

// RegisterRoutes mounts auth endpoints on the router.
func (h *Handler) RegisterRoutes(r chi.Router, mgr *auth.Manager) {
	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Post("/register", h.Register)
		r.Post("/login", h.Login)
		r.Post("/refresh", h.Refresh)
		r.Post("/logout", h.Logout)
	})

	r.Group(func(r chi.Router) {
		r.Use(mgr.Middleware)
		r.Get("/api/v1/me", h.Me)
		r.Patch("/api/v1/me", h.UpdateMe)
	})
}
