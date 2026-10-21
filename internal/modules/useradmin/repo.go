package useradmin

import (
	"context"

	"nolsatu-api/internal/platform/db"
	"nolsatu-api/internal/platform/dbconv"
)

// Repository wraps sqlc queries for user administration.
type Repository struct {
	q *db.Queries
}

func NewRepository(q *db.Queries) *Repository { return &Repository{q: q} }

func (r *Repository) List(ctx context.Context, search *string, limit, offset int32) ([]db.User, error) {
	return r.q.ListUsers(ctx, db.ListUsersParams{
		Search: dbconv.ToText(search),
		Limit:  limit,
		Offset: offset,
	})
}

func (r *Repository) Count(ctx context.Context, search *string) (int64, error) {
	return r.q.CountUsers(ctx, dbconv.ToText(search))
}

func (r *Repository) UpdateProfile(ctx context.Context, id string, name *string) (db.User, error) {
	return r.q.UpdateUserProfile(ctx, db.UpdateUserProfileParams{
		ID:          dbconv.ToUUID(id),
		DisplayName: dbconv.ToText(name),
	})
}

func (r *Repository) UpdateRole(ctx context.Context, id, role string) (db.User, error) {
	return r.q.UpdateUserRole(ctx, db.UpdateUserRoleParams{
		ID:   dbconv.ToUUID(id),
		Role: role,
	})
}

func (r *Repository) UpdateActive(ctx context.Context, id string, active bool) (db.User, error) {
	return r.q.UpdateUserActive(ctx, db.UpdateUserActiveParams{
		ID:       dbconv.ToUUID(id),
		IsActive: active,
	})
}

func (r *Repository) GetByID(ctx context.Context, id string) (db.User, error) {
	return r.q.GetUserByID(ctx, dbconv.ToUUID(id))
}

func (r *Repository) RevokeTokens(ctx context.Context, id string) error {
	return r.q.RevokeAllUserTokens(ctx, dbconv.ToUUID(id))
}
