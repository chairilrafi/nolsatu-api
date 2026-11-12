-- name: ListTracks :many
SELECT * FROM tracks
WHERE deleted_at IS NULL
  AND (sqlc.arg('include_unpublished')::boolean = true OR published = true)
ORDER BY position, title;

-- name: GetTrackBySlug :one
SELECT * FROM tracks WHERE slug = $1 AND deleted_at IS NULL;

-- name: GetTrackByID :one
SELECT * FROM tracks WHERE id = $1 AND deleted_at IS NULL;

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
WHERE track_id = sqlc.arg('track_id') AND deleted_at IS NULL AND published = true;

-- name: GetChapterMetaByID :one
SELECT c.id, c.slug AS chapter_slug, c.title AS chapter_title,
       c.position AS chapter_position, t.slug AS track_slug, t.title AS track_title,
       t.id AS track_id
FROM chapters c
JOIN tracks t ON t.id = c.track_id
WHERE c.id = sqlc.arg('id') AND c.deleted_at IS NULL AND t.deleted_at IS NULL;

-- name: UpsertTrack :one
INSERT INTO tracks (slug, title, tagline, description, language, position, status, published, intro_md)
VALUES (sqlc.arg('slug'), sqlc.arg('title'), sqlc.arg('tagline'), sqlc.arg('description'),
        sqlc.arg('language'), sqlc.arg('position'), sqlc.arg('status'), sqlc.arg('published'),
        sqlc.arg('intro_md'))
ON CONFLICT (slug) WHERE deleted_at IS NULL
DO UPDATE SET title = EXCLUDED.title, tagline = EXCLUDED.tagline,
              description = EXCLUDED.description, language = EXCLUDED.language,
              position = EXCLUDED.position, status = EXCLUDED.status,
              published = EXCLUDED.published, intro_md = EXCLUDED.intro_md,
              updated_at = now()
RETURNING *;

-- name: UpsertChapter :one
INSERT INTO chapters (track_id, slug, title, summary, content_md, position, published)
VALUES (sqlc.arg('track_id'), sqlc.arg('slug'), sqlc.arg('title'), sqlc.arg('summary'),
        sqlc.arg('content_md'), sqlc.arg('position'), sqlc.arg('published'))
ON CONFLICT (track_id, slug) WHERE deleted_at IS NULL
DO UPDATE SET title = EXCLUDED.title, summary = EXCLUDED.summary,
              content_md = EXCLUDED.content_md, position = EXCLUDED.position,
              published = EXCLUDED.published, updated_at = now()
RETURNING *;
