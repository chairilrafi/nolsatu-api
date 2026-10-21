-- name: ListTracks :many
SELECT * FROM tracks
WHERE deleted_at IS NULL
  AND (sqlc.arg('include_unpublished')::boolean = true OR published = true)
ORDER BY position, title;

-- name: GetTrackBySlug :one
SELECT * FROM tracks WHERE slug = $1 AND deleted_at IS NULL;

-- name: ListChaptersByTrack :many
SELECT * FROM chapters
WHERE track_id = sqlc.arg('track_id')
  AND deleted_at IS NULL
  AND (sqlc.arg('include_unpublished')::boolean = true OR published = true)
ORDER BY position, title;

-- name: GetChapterBySlug :one
SELECT c.* FROM chapters c
JOIN tracks t ON t.id = c.track_id
WHERE t.slug = sqlc.arg('track_slug')
  AND c.slug = sqlc.arg('chapter_slug')
  AND c.deleted_at IS NULL AND t.deleted_at IS NULL;

-- name: CountChaptersByTrack :one
SELECT count(*) FROM chapters
WHERE track_id = $1 AND deleted_at IS NULL AND published = true;

-- name: UpsertTrack :one
INSERT INTO tracks (slug, title, tagline, description, language, position, status, published)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (slug) WHERE deleted_at IS NULL
DO UPDATE SET title = EXCLUDED.title, tagline = EXCLUDED.tagline,
              description = EXCLUDED.description, language = EXCLUDED.language,
              position = EXCLUDED.position, status = EXCLUDED.status,
              published = EXCLUDED.published, updated_at = now()
RETURNING *;

-- name: UpsertChapter :one
INSERT INTO chapters (track_id, slug, title, summary, content_md, position, published)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (track_id, slug) WHERE deleted_at IS NULL
DO UPDATE SET title = EXCLUDED.title, summary = EXCLUDED.summary,
              content_md = EXCLUDED.content_md, position = EXCLUDED.position,
              published = EXCLUDED.published, updated_at = now()
RETURNING *;

-- name: GetChapterMetaByID :one
SELECT c.id, c.slug AS chapter_slug, c.title AS chapter_title, t.slug AS track_slug
FROM chapters c
JOIN tracks t ON t.id = c.track_id
WHERE c.id = sqlc.arg('id') AND c.deleted_at IS NULL AND t.deleted_at IS NULL;
