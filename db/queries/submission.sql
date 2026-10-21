-- name: CreateSubmission :one
INSERT INTO submissions (user_id, chapter_id, output_text, note)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: CreateSubmissionFile :one
INSERT INTO submission_files (submission_id, bucket_key, filename, mime, size_bytes, sha256)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetSubmissionByID :one
SELECT * FROM submissions WHERE id = $1 AND deleted_at IS NULL;

-- name: ListFilesBySubmission :many
SELECT * FROM submission_files WHERE submission_id = $1 ORDER BY created_at;

-- name: ListSubmissionsByUser :many
SELECT s.*, c.slug AS chapter_slug, c.title AS chapter_title, c.position AS chapter_position,
       t.slug AS track_slug, t.title AS track_title
FROM submissions s
JOIN chapters c ON c.id = s.chapter_id
JOIN tracks t ON t.id = c.track_id
WHERE s.user_id = $1 AND s.deleted_at IS NULL
ORDER BY s.created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountSubmissionsByUser :one
SELECT count(*) FROM submissions WHERE user_id = $1 AND deleted_at IS NULL;

-- name: ListSubmissionsForReview :many
SELECT s.*, c.slug AS chapter_slug, c.title AS chapter_title,
       t.slug AS track_slug, t.title AS track_title,
       u.display_name AS user_display_name, u.email AS user_email
FROM submissions s
JOIN chapters c ON c.id = s.chapter_id
JOIN tracks t ON t.id = c.track_id
JOIN users u ON u.id = s.user_id
WHERE s.deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR s.status = sqlc.narg('status')::text)
ORDER BY
  CASE s.status WHEN 'pending' THEN 0 ELSE 1 END,
  s.created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountSubmissionsForReview :one
SELECT count(*) FROM submissions s
WHERE s.deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR s.status = sqlc.narg('status')::text);

-- name: CountUserSubmissionsSince :one
SELECT count(*) FROM submissions
WHERE user_id = $1 AND deleted_at IS NULL AND created_at >= $2;

-- name: CountUserPendingSubmissions :one
SELECT count(*) FROM submissions
WHERE user_id = $1 AND deleted_at IS NULL AND status = 'pending';

-- name: ApproveSubmission :one
UPDATE submissions
SET status = 'approved', reviewed_by = $2, reviewed_at = now(),
    review_note = $3, updated_at = now()
WHERE id = $1 AND status = 'pending' AND deleted_at IS NULL
RETURNING *;

-- name: RejectSubmission :one
UPDATE submissions
SET status = 'rejected', reviewed_by = $2, reviewed_at = now(),
    review_note = $3, updated_at = now()
WHERE id = $1 AND status = 'pending' AND deleted_at IS NULL
RETURNING *;

-- name: LatestStatusPerChapter :many
-- Latest submission per (track, chapter) for one user. Used to derive chapter
-- progress in a single query instead of N+1 lookups.
SELECT DISTINCT ON (s.chapter_id)
       t.slug AS track_slug,
       c.slug AS chapter_slug,
       s.id,
       s.status,
       s.created_at
FROM submissions s
JOIN chapters c ON c.id = s.chapter_id
JOIN tracks t ON t.id = c.track_id
WHERE s.user_id = sqlc.arg('user_id') AND s.deleted_at IS NULL
ORDER BY s.chapter_id, s.created_at DESC;

-- name: CountApprovedByUser :one
SELECT count(*) FROM submissions
WHERE user_id = $1 AND status = 'approved' AND deleted_at IS NULL;
