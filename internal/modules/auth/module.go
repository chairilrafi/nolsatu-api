package auth

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"nolsatu-api/internal/platform/auth"
	"nolsatu-api/internal/platform/config"
	"nolsatu-api/internal/platform/db"
)

// Module bundles the auth handler and service.
type Module struct {
	Handler *Handler
	Service *Service
}

// New wires the auth module and hooks the live user-status resolver into the
// JWT middleware (role changes and deactivation apply immediately).
func New(q *db.Queries, mgr *auth.Manager, cfg *config.Config) *Module {
	repo := NewRepository(q)
	mgr.SetUserStatusResolver(func(ctx context.Context, userID string) (auth.UserStatus, error) {
		u, err := repo.GetUserByID(ctx, userID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return auth.UserStatus{Active: false}, nil
			}
			return auth.UserStatus{}, err
		}
		return auth.UserStatus{Role: u.Role, Active: u.IsActive}, nil
	})
	svc := NewService(repo, mgr, cfg)
	return &Module{Handler: NewHandler(svc), Service: svc}
}
