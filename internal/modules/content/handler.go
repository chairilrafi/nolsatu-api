package content

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"nolsatu-api/internal/platform/auth"
	"nolsatu-api/internal/platform/httpserver"
)

// Handler exposes content endpoints.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func principalID(r *http.Request) string {
	if p := auth.PrincipalFrom(r.Context()); p != nil {
		return p.UserID
	}
	return ""
}

// ListTracks handles GET /api/v1/tracks.
func (h *Handler) ListTracks(w http.ResponseWriter, r *http.Request) {
	tracks, err := h.svc.ListTracks(r.Context(), principalID(r))
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, tracks, nil)
}

// TrackDetail handles GET /api/v1/tracks/{slug}.
func (h *Handler) TrackDetail(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	detail, err := h.svc.TrackDetail(r.Context(), principalID(r), slug)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, detail, nil)
}

// Chapter handles GET /api/v1/tracks/{slug}/chapters/{chapterSlug}.
func (h *Handler) Chapter(w http.ResponseWriter, r *http.Request) {
	trackSlug := chi.URLParam(r, "slug")
	chapterSlug := chi.URLParam(r, "chapterSlug")
	chapter, err := h.svc.Chapter(r.Context(), principalID(r), trackSlug, chapterSlug)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, chapter, nil)
}
