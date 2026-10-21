package auth

import (
	"context"

	"nolsatu-api/internal/platform/db"
	"nolsatu-api/internal/platform/dbconv"
)

// Repository wraps the sqlc Querier for auth-related queries.
type Repository struct {
	q *db.Queries
}

func NewRepository(q *db.Queries) *Repository { return &Repository{q: q} }

func (r *Repository) CreateUser(ctx context.Context, a db.CreateUserParams) (db.User, error) {
	return r.q.CreateUser(ctx, a)
}

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (db.User, error) {
	return r.q.GetUserByEmail(ctx, email)
}

func (r *Repository) GetUserByID(ctx context.Context, id string) (db.User, error) {
	return r.q.GetUserByID(ctx, dbconv.ToUUID(id))
}

func (r *Repository) UpdateUserProfile(ctx context.Context, a db.UpdateUserProfileParams) (db.User, error) {
	return r.q.UpdateUserProfile(ctx, a)
}

func (r *Repository) CreateRefreshToken(ctx context.Context, a db.CreateRefreshTokenParams) (db.RefreshToken, error) {
	return r.q.CreateRefreshToken(ctx, a)
}

func (r *Repository) GetRefreshToken(ctx context.Context, hash string) (db.RefreshToken, error) {
	return r.q.GetRefreshToken(ctx, hash)
}

func (r *Repository) RevokeRefreshToken(ctx context.Context, hash string) error {
	return r.q.RevokeRefreshToken(ctx, hash)
}

func (r *Repository) RevokeAllUserTokens(ctx context.Context, userID string) error {
	return r.q.RevokeAllUserTokens(ctx, dbconv.ToUUID(userID))
}
