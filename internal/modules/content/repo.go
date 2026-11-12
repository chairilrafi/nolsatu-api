package content

import (
	"context"

	"nolsatu-api/internal/platform/db"
	"nolsatu-api/internal/platform/dbconv"
)

// Repository wraps sqlc queries for content.
type Repository struct {
	q *db.Queries
}

func NewRepository(q *db.Queries) *Repository { return &Repository{q: q} }

func (r *Repository) ListTracks(ctx context.Context, includeUnpublished bool) ([]db.Track, error) {
	return r.q.ListTracks(ctx, includeUnpublished)
}

func (r *Repository) GetTrackBySlug(ctx context.Context, slug string) (db.Track, error) {
	return r.q.GetTrackBySlug(ctx, slug)
}

func (r *Repository) ListChaptersByTrack(ctx context.Context, trackID string, includeUnpublished bool) ([]db.Chapter, error) {
	return r.q.ListChaptersByTrack(ctx, db.ListChaptersByTrackParams{
		TrackID:            dbconv.ToUUID(trackID),
		IncludeUnpublished: includeUnpublished,
	})
}

func (r *Repository) GetChapterBySlug(ctx context.Context, trackSlug, chapterSlug string) (db.Chapter, error) {
	return r.q.GetChapterBySlug(ctx, db.GetChapterBySlugParams{
		TrackSlug:   trackSlug,
		ChapterSlug: chapterSlug,
	})
}

func (r *Repository) CountChaptersByTrack(ctx context.Context, trackID string) (int64, error) {
	return r.q.CountChaptersByTrack(ctx, dbconv.ToUUID(trackID))
}

func (r *Repository) UpsertTrack(ctx context.Context, a db.UpsertTrackParams) (db.Track, error) {
	return r.q.UpsertTrack(ctx, a)
}

func (r *Repository) UpsertChapter(ctx context.Context, a db.UpsertChapterParams) (db.Chapter, error) {
	return r.q.UpsertChapter(ctx, a)
}

func (r *Repository) ChapterMeta(ctx context.Context, chapterID string) (db.GetChapterMetaByIDRow, error) {
	return r.q.GetChapterMetaByID(ctx, dbconv.ToUUID(chapterID))
}

func (r *Repository) ChapterByID(ctx context.Context, id string) (db.GetChapterMetaByIDRow, error) {
	return r.q.GetChapterMetaByID(ctx, dbconv.ToUUID(id))
}

func (r *Repository) TrackByID(ctx context.Context, id string) (db.Track, error) {
	return r.q.GetTrackByID(ctx, dbconv.ToUUID(id))
}
