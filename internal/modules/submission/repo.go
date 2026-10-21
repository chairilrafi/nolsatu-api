package submission

import (
	"context"
	"time"

	"nolsatu-api/internal/platform/db"
	"nolsatu-api/internal/platform/dbconv"
)

// Repository wraps sqlc queries for submissions.
type Repository struct {
	q *db.Queries
}

func NewRepository(q *db.Queries) *Repository { return &Repository{q: q} }

func (r *Repository) Create(ctx context.Context, a db.CreateSubmissionParams) (db.Submission, error) {
	return r.q.CreateSubmission(ctx, a)
}

func (r *Repository) CreateFile(ctx context.Context, a db.CreateSubmissionFileParams) (db.SubmissionFile, error) {
	return r.q.CreateSubmissionFile(ctx, a)
}

func (r *Repository) Get(ctx context.Context, id string) (db.Submission, error) {
	return r.q.GetSubmissionByID(ctx, dbconv.ToUUID(id))
}

func (r *Repository) Files(ctx context.Context, submissionID string) ([]db.SubmissionFile, error) {
	return r.q.ListFilesBySubmission(ctx, dbconv.ToUUID(submissionID))
}

func (r *Repository) ByUser(ctx context.Context, userID string, limit, offset int32) ([]db.ListSubmissionsByUserRow, error) {
	return r.q.ListSubmissionsByUser(ctx, db.ListSubmissionsByUserParams{
		UserID: dbconv.ToUUID(userID),
		Limit:  limit,
		Offset: offset,
	})
}

func (r *Repository) CountByUser(ctx context.Context, userID string) (int64, error) {
	return r.q.CountSubmissionsByUser(ctx, dbconv.ToUUID(userID))
}

func (r *Repository) ForReview(ctx context.Context, status *string, limit, offset int32) ([]db.ListSubmissionsForReviewRow, error) {
	return r.q.ListSubmissionsForReview(ctx, db.ListSubmissionsForReviewParams{
		Status: dbconv.ToText(status),
		Limit:  limit,
		Offset: offset,
	})
}

func (r *Repository) CountForReview(ctx context.Context, status *string) (int64, error) {
	return r.q.CountSubmissionsForReview(ctx, dbconv.ToText(status))
}

func (r *Repository) CountSince(ctx context.Context, userID string, since time.Time) (int64, error) {
	return r.q.CountUserSubmissionsSince(ctx, db.CountUserSubmissionsSinceParams{
		UserID:    dbconv.ToUUID(userID),
		CreatedAt: dbconv.ToTimestamptz(since),
	})
}

func (r *Repository) CountPending(ctx context.Context, userID string) (int64, error) {
	return r.q.CountUserPendingSubmissions(ctx, dbconv.ToUUID(userID))
}

func (r *Repository) LatestStatuses(ctx context.Context, userID string) ([]db.LatestStatusPerChapterRow, error) {
	return r.q.LatestStatusPerChapter(ctx, dbconv.ToUUID(userID))
}

func (r *Repository) Approve(ctx context.Context, id, reviewerID, note string) (db.Submission, error) {
	return r.q.ApproveSubmission(ctx, db.ApproveSubmissionParams{
		ID:         dbconv.ToUUID(id),
		ReviewedBy: dbconv.ToUUID(reviewerID),
		ReviewNote: dbconv.ToTextVal(note),
	})
}

func (r *Repository) Reject(ctx context.Context, id, reviewerID, note string) (db.Submission, error) {
	return r.q.RejectSubmission(ctx, db.RejectSubmissionParams{
		ID:         dbconv.ToUUID(id),
		ReviewedBy: dbconv.ToUUID(reviewerID),
		ReviewNote: dbconv.ToTextVal(note),
	})
}
