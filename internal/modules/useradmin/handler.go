package useradmin

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"nolsatu-api/internal/platform/httpserver"
	"nolsatu-api/internal/platform/validate"
)

// Handler exposes admin user endpoints.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// List handles GET /api/v1/admin/users.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	page, limit := httpserver.ParsePageLimit(r, 20)
	items, total, err := h.svc.List(r.Context(), r.URL.Query().Get("search"), page, limit)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	totalPages := int(total) / limit
	if int(total)%limit != 0 {
		totalPages++
	}
	httpserver.WriteJSON(w, http.StatusOK, items, httpserver.Paginated{
		Total: int(total), Page: page, Limit: limit, TotalPages: totalPages,
	})
}

// Update handles PATCH /api/v1/admin/users/{id}.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	var in UpdateRequest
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
	item, err := h.svc.Update(r.Context(), chi.URLParam(r, "id"), in)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, item, nil)
}
