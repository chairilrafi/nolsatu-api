package quiz

import (
	"github.com/go-chi/chi/v5"

	"nolsatu-api/internal/platform/auth"
)

// RegisterRoutes mounts quiz endpoints.
func (h *Handler) RegisterRoutes(r chi.Router, mgr *auth.Manager) {
	r.Group(func(r chi.Router) {
		r.Use(mgr.Middleware)
		r.Get("/api/v1/tracks/{slug}/chapters/{chapterSlug}/quiz", h.ChapterQuiz)
		r.Get("/api/v1/tracks/{slug}/exam", h.FinalExam)
		r.Post("/api/v1/quizzes/{quizId}/attempts", h.Submit)
	})
}
