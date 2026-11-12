package quiz

import (
	"context"

	"nolsatu-api/internal/platform/db"
	"nolsatu-api/internal/platform/dbconv"
)

// Repository wraps sqlc queries for quizzes.
type Repository struct {
	q *db.Queries
}

func NewRepository(q *db.Queries) *Repository { return &Repository{q: q} }

func (r *Repository) ByChapter(ctx context.Context, trackSlug, chapterSlug string) (db.Quiz, error) {
	return r.q.GetChapterQuiz(ctx, db.GetChapterQuizParams{
		TrackSlug:   trackSlug,
		ChapterSlug: chapterSlug,
	})
}

func (r *Repository) FinalExam(ctx context.Context, trackSlug string) (db.Quiz, error) {
	return r.q.GetFinalExam(ctx, trackSlug)
}

func (r *Repository) Items(ctx context.Context, quizID string) ([]db.QuizItem, error) {
	return r.q.ListQuizItems(ctx, dbconv.ToUUID(quizID))
}

func (r *Repository) ByID(ctx context.Context, quizID string) (db.Quiz, error) {
	return r.q.GetQuizByID(ctx, dbconv.ToUUID(quizID))
}

func (r *Repository) CreateAttempt(ctx context.Context, a db.CreateQuizAttemptParams) (db.QuizAttempt, error) {
	return r.q.CreateQuizAttempt(ctx, a)
}

func (r *Repository) CreateAnswer(ctx context.Context, a db.CreateQuizAnswerParams) (db.QuizAnswer, error) {
	return r.q.CreateQuizAnswer(ctx, a)
}

func (r *Repository) LatestResults(ctx context.Context, userID string) ([]db.LatestQuizResultsRow, error) {
	return r.q.LatestQuizResults(ctx, dbconv.ToUUID(userID))
}

func (r *Repository) RecentAttempts(ctx context.Context, userID string, limit int32) ([]db.QuizAttempt, error) {
	return r.q.ListAttemptsByUser(ctx, db.ListAttemptsByUserParams{
		UserID:     dbconv.ToUUID(userID),
		LimitCount: limit,
	})
}

func (r *Repository) CountPassedForTrack(ctx context.Context, userID, trackID string) (int64, error) {
	return r.q.CountPassedChapterQuizzes(ctx, db.CountPassedChapterQuizzesParams{
		UserID:  dbconv.ToUUID(userID),
		TrackID: dbconv.ToUUID(trackID),
	})
}

func (r *Repository) HasFinalExam(ctx context.Context, trackID string) (bool, error) {
	return r.q.HasFinalExam(ctx, dbconv.ToUUID(trackID))
}

func (r *Repository) UpsertChapterQuiz(ctx context.Context, a db.UpsertChapterQuizParams) (db.Quiz, error) {
	return r.q.UpsertChapterQuiz(ctx, a)
}

func (r *Repository) UpsertFinalExam(ctx context.Context, a db.UpsertFinalExamParams) (db.Quiz, error) {
	return r.q.UpsertFinalExam(ctx, a)
}

func (r *Repository) UpsertItem(ctx context.Context, a db.UpsertQuizItemParams) (db.QuizItem, error) {
	return r.q.UpsertQuizItem(ctx, a)
}

func (r *Repository) CountChapterQuizzes(ctx context.Context, trackID string) (int64, error) {
	return r.q.CountChapterQuizzes(ctx, dbconv.ToUUID(trackID))
}
