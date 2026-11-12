package feedback

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"nolsatu-api/internal/platform/auth"
	"nolsatu-api/internal/platform/httpserver"
	"nolsatu-api/internal/platform/validate"
)

// Handler exposes public feedback submission and the admin inbox.
type Handler struct {
	svc *Service
}

// NewHandler builds the handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Create handles POST /api/v1/feedback. Public: no token required.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in CreateInput
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		httpserver.WriteError(w, httpserver.BadRequest("Body JSON tidak valid"))
		return
	}
	if err := validate.Struct(in); err != nil {
		httpserver.WriteError(w, err)
		return
	}

	userID := ""
	if p := auth.PrincipalFrom(r.Context()); p != nil {
		userID = p.UserID
	}

	receipt, err := h.svc.Submit(r.Context(), in, Client{
		IP:        remoteIP(r),
		UserAgent: r.UserAgent(),
		UserID:    userID,
	})
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusCreated, receipt, nil)
}

// List handles GET /api/v1/admin/feedback.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	page, limit := httpserver.ParsePageLimit(r, 20)
	items, meta, total, err := h.svc.List(
		r.Context(),
		r.URL.Query().Get("status"),
		r.URL.Query().Get("kind"),
		page,
		limit,
	)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	totalPages := int(total) / limit
	if int(total)%limit != 0 {
		totalPages++
	}
	httpserver.WriteJSON(w, http.StatusOK, items, struct {
		httpserver.Paginated
		Counters Meta `json:"counters"`
	}{
		Paginated: httpserver.Paginated{
			Total: int(total), Page: page, Limit: limit, TotalPages: totalPages,
		},
		Counters: meta,
	})
}

// UpdateStatus handles PATCH /api/v1/admin/feedback/{id}.
func (h *Handler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	var in UpdateStatusInput
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		httpserver.WriteError(w, httpserver.BadRequest("Body JSON tidak valid"))
		return
	}
	if err := validate.Struct(in); err != nil {
		httpserver.WriteError(w, err)
		return
	}
	item, err := h.svc.UpdateStatus(r.Context(), chi.URLParam(r, "id"), in)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, item, nil)
}

// Delete handles DELETE /api/v1/admin/feedback/{id} (soft delete).
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Archive(r.Context(), chi.URLParam(r, "id")); err != nil {
		httpserver.WriteError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]bool{"deleted": true}, nil)
}

func remoteIP(r *http.Request) string {
	// RealIP middleware already rewrote RemoteAddr from X-Forwarded-For when the
	// header is present and trusted by the proxy.
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return strings.TrimSpace(r.RemoteAddr)
	}
	return host
}
