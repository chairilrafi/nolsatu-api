package submission

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"nolsatu-api/internal/platform/auth"
	"nolsatu-api/internal/platform/httpserver"
	"nolsatu-api/internal/platform/validate"
)

// Handler exposes submission endpoints.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Create handles POST /api/v1/submissions (multipart/form-data).
// Fields: track_slug, chapter_slug, output_text, note, files (repeatable).
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	p := auth.PrincipalFrom(r.Context())
	if p == nil {
		httpserver.WriteError(w, httpserver.Unauthorized("Autentikasi diperlukan"))
		return
	}

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		httpserver.WriteError(w, httpserver.BadRequest("Form tidak valid atau terlalu besar"))
		return
	}
	form := r.MultipartForm
	files := form.File["files"]

	inputs := make([]FileInput, 0, len(files))
	for _, header := range files {
		opened, err := header.Open()
		if err != nil {
			httpserver.WriteError(w, httpserver.BadRequest("Gagal membaca berkas"))
			return
		}
		data, err := io.ReadAll(io.LimitReader(opened, h.svc.cfg.MaxFileBytes+1))
		opened.Close()
		if err != nil {
			httpserver.WriteError(w, httpserver.BadRequest("Gagal membaca berkas"))
			return
		}
		if int64(len(data)) > h.svc.cfg.MaxFileBytes {
			httpserver.WriteError(w, httpserver.BadRequest(
				fmt.Sprintf("%s melebihi batas %d MB", header.Filename, h.svc.cfg.MaxFileBytes>>20)))
			return
		}
		mime := header.Header.Get("Content-Type")
		if mime == "" {
			mime = "text/plain"
		}
		inputs = append(inputs, FileInput{
			Filename:  header.Filename,
			Mime:      mime,
			SizeBytes: int64(len(data)),
			Data:      data,
			SHA256:    Checksum(data),
		})
	}

	trackSlug := firstValue(form.Value["track_slug"])
	chapterSlug := firstValue(form.Value["chapter_slug"])
	if trackSlug == "" || chapterSlug == "" {
		httpserver.WriteError(w, httpserver.BadRequest("track_slug dan chapter_slug wajib diisi"))
		return
	}

	view, err := h.svc.Create(r.Context(), CreateInput{
		UserID:      p.UserID,
		TrackSlug:   trackSlug,
		ChapterSlug: chapterSlug,
		OutputText:  firstValue(form.Value["output_text"]),
		Note:        firstValue(form.Value["note"]),
		Files:       inputs,
	})
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusCreated, view, nil)
}

// ListMine handles GET /api/v1/submissions.
func (h *Handler) ListMine(w http.ResponseWriter, r *http.Request) {
	p := auth.PrincipalFrom(r.Context())
	if p == nil {
		httpserver.WriteError(w, httpserver.Unauthorized("Autentikasi diperlukan"))
		return
	}
	page, limit := httpserver.ParsePageLimit(r, 20)
	items, total, err := h.svc.ListByUser(r.Context(), p.UserID, page, limit)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, items, paginate(total, page, limit))
}

// Get handles GET /api/v1/submissions/{id}.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	p := auth.PrincipalFrom(r.Context())
	if p == nil {
		httpserver.WriteError(w, httpserver.Unauthorized("Autentikasi diperlukan"))
		return
	}
	item, err := h.svc.Get(r.Context(), p.UserID, p.IsAdmin(), chi.URLParam(r, "id"))
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, item, nil)
}

// DownloadFile handles GET /api/v1/submissions/{id}/files/{fileId}.
func (h *Handler) DownloadFile(w http.ResponseWriter, r *http.Request) {
	p := auth.PrincipalFrom(r.Context())
	if p == nil {
		httpserver.WriteError(w, httpserver.Unauthorized("Autentikasi diperlukan"))
		return
	}
	body, mime, filename, err := h.svc.File(r.Context(), p.UserID, p.IsAdmin(),
		chi.URLParam(r, "id"), chi.URLParam(r, "fileId"))
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Disposition",
		fmt.Sprintf("attachment; filename=%q", strings.ReplaceAll(filename, `"`, "")))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

// AdminList handles GET /api/v1/admin/submissions.
func (h *Handler) AdminList(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	var statusPtr *string
	if status != "" && status != "all" {
		if status != "pending" && status != "approved" && status != "rejected" {
			httpserver.WriteError(w, httpserver.BadRequest("Status tidak valid"))
			return
		}
		statusPtr = &status
	}
	page, limit := httpserver.ParsePageLimit(r, 20)
	items, total, err := h.svc.ForReview(r.Context(), statusPtr, page, limit)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, items, paginate(total, page, limit))
}

// AdminReview handles POST /api/v1/admin/submissions/{id}/review.
func (h *Handler) AdminReview(w http.ResponseWriter, r *http.Request) {
	p := auth.PrincipalFrom(r.Context())
	if p == nil {
		httpserver.WriteError(w, httpserver.Unauthorized("Autentikasi diperlukan"))
		return
	}
	var in ReviewInput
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
	item, err := h.svc.Review(r.Context(), p.UserID, chi.URLParam(r, "id"), in)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, item, nil)
}

func firstValue(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func paginate(total int64, page, limit int) httpserver.Paginated {
	totalPages := int(total) / limit
	if int(total)%limit != 0 {
		totalPages++
	}
	return httpserver.Paginated{Total: int(total), Page: page, Limit: limit, TotalPages: totalPages}
}
