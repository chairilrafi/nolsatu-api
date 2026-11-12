package feedback

import (
	"context"
	"time"

	"nolsatu-api/internal/platform/db"
	"nolsatu-api/internal/platform/dbconv"
)

// Repository wraps sqlc queries for feedback.
type Repository struct {
	q *db.Queries
}

// NewRepository builds a feedback repository.
func NewRepository(q *db.Queries) *Repository { return &Repository{q: q} }

// Create inserts one feedback row.
func (r *Repository) Create(ctx context.Context, a db.CreateFeedbackParams) (db.Feedback, error) {
	return r.q.CreateFeedback(ctx, a)
}

// List returns a page filtered by status/kind.
func (r *Repository) List(
	ctx context.Context, status, kind *string, limit, offset int32,
) ([]db.Feedback, error) {
	return r.q.ListFeedback(ctx, db.ListFeedbackParams{
		Status: dbconv.ToText(status),
		Kind:   dbconv.ToText(kind),
		Limit:  limit,
		Offset: offset,
	})
}

// Count returns the total for the same filter.
func (r *Repository) Count(ctx context.Context, status, kind *string) (int64, error) {
	return r.q.CountFeedback(ctx, db.CountFeedbackParams{
		Status: dbconv.ToText(status),
		Kind:   dbconv.ToText(kind),
	})
}

// CountSince counts submissions from one ip hash since a point in time.
func (r *Repository) CountSince(ctx context.Context, ipHash string, since time.Time) (int64, error) {
	return r.q.CountFeedbackSince(ctx, db.CountFeedbackSinceParams{
		IpHash:    ipHash,
		CreatedAt: dbconv.ToTimestamptz(since),
	})
}

// UpdateStatus changes triage state.
func (r *Repository) UpdateStatus(ctx context.Context, id string, status string) (db.Feedback, error) {
	return r.q.UpdateFeedbackStatus(ctx, db.UpdateFeedbackStatusParams{
		ID:     dbconv.ToUUID(id),
		Status: status,
	})
}

// SoftDelete hides one row without losing it.
func (r *Repository) SoftDelete(ctx context.Context, id string) error {
	return r.q.SoftDeleteFeedback(ctx, dbconv.ToUUID(id))
}
