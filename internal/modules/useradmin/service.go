package useradmin

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"

	"nolsatu-api/internal/platform/db"
	"nolsatu-api/internal/platform/dbconv"
	"nolsatu-api/internal/platform/httpserver"
)

// Service implements admin user management.
type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

// List returns a page of users.
func (s *Service) List(ctx context.Context, search string, page, limit int) ([]UserView, int64, error) {
	var searchPtr *string
	if trimmed := strings.TrimSpace(search); trimmed != "" {
		searchPtr = &trimmed
	}
	total, err := s.repo.Count(ctx, searchPtr)
	if err != nil {
		return nil, 0, httpserver.Internal("Gagal menghitung user")
	}
	rows, err := s.repo.List(ctx, searchPtr, int32(limit), int32((page-1)*limit))
	if err != nil {
		return nil, 0, httpserver.Internal("Gagal membaca user")
	}
	out := make([]UserView, 0, len(rows))
	for _, row := range rows {
		out = append(out, view(row))
	}
	return out, total, nil
}

// Update patches one user. Deactivating revokes all refresh tokens so the
// session cannot be extended; the auth middleware also re-checks is_active.
func (s *Service) Update(ctx context.Context, id string, in UpdateRequest) (*UserView, error) {
	row, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, httpserver.NotFound("User tidak ditemukan")
		}
		return nil, httpserver.Internal("Gagal membaca user")
	}

	if in.DisplayName != nil {
		row, err = s.repo.UpdateProfile(ctx, id, in.DisplayName)
		if err != nil {
			return nil, httpserver.Internal("Gagal memperbarui nama")
		}
	}
	if in.Role != nil && *in.Role != row.Role {
		row, err = s.repo.UpdateRole(ctx, id, *in.Role)
		if err != nil {
			return nil, httpserver.Internal("Gagal memperbarui role")
		}
		// Role changes must take effect immediately: existing access tokens
		// carry the old role in claims, so force a re-login.
		_ = s.repo.RevokeTokens(ctx, id)
	}
	if in.IsActive != nil && *in.IsActive != row.IsActive {
		row, err = s.repo.UpdateActive(ctx, id, *in.IsActive)
		if err != nil {
			return nil, httpserver.Internal("Gagal memperbarui status")
		}
		if !*in.IsActive {
			_ = s.repo.RevokeTokens(ctx, id)
		}
	}

	v := view(row)
	return &v, nil
}

func view(u db.User) UserView {
	return UserView{
		ID:          dbconv.UUID(u.ID),
		Email:       u.Email,
		DisplayName: u.DisplayName,
		Role:        u.Role,
		IsActive:    u.IsActive,
		JoinedAt:    dbconv.Timestamptz(u.CreatedAt),
	}
}
