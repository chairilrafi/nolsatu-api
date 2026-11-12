package quiz

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"nolsatu-api/internal/platform/auth"
	"nolsatu-api/internal/platform/httpserver"
	"nolsatu-api/internal/platform/validate"
)

// Handler exposes quiz endpoints.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func userID(r *http.Request) string {
	if p := auth.PrincipalFrom(r.Context()); p != nil {
		return p.UserID
	}
	return ""
}

// ChapterQuiz handles GET /api/v1/tracks/{slug}/chapters/{chapterSlug}/quiz.
func (h *Handler) ChapterQuiz(w http.ResponseWriter, r *http.Request) {
	quiz, err := h.svc.ChapterQuiz(r.Context(), userID(r),
		chi.URLParam(r, "slug"), chi.URLParam(r, "chapterSlug"))
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, quiz, nil)
}

// FinalExam handles GET /api/v1/tracks/{slug}/exam.
func (h *Handler) FinalExam(w http.ResponseWriter, r *http.Request) {
	quiz, err := h.svc.FinalExam(r.Context(), userID(r), chi.URLParam(r, "slug"))
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, quiz, nil)
}

// Submit handles POST /api/v1/quizzes/{quizId}/attempts.
func (h *Handler) Submit(w http.ResponseWriter, r *http.Request) {
	uid := userID(r)
	if uid == "" {
		httpserver.WriteError(w, httpserver.Unauthorized("Autentikasi diperlukan"))
		return
	}
	var in SubmitInput
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		httpserver.WriteError(w, httpserver.BadRequest("Body JSON tidak valid"))
		return
	}
	if err := validate.Struct(in); err != nil {
		httpserver.WriteError(w, err)
		return
	}
	result, err := h.svc.Submit(r.Context(), uid, chi.URLParam(r, "quizId"), in)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusCreated, result, nil)
}
