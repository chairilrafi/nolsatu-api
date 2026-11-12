-- name: CreateFeedback :one
INSERT INTO feedback (kind, name, email, message, user_id, ip_hash, user_agent)
VALUES ($1, $2, $3, $4, sqlc.narg('user_id'), $5, $6)
RETURNING *;

-- name: ListFeedback :many
SELECT * FROM feedback
WHERE deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
  AND (sqlc.narg('kind')::text IS NULL OR kind = sqlc.narg('kind')::text)
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountFeedback :one
SELECT count(*) FROM feedback
WHERE deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
  AND (sqlc.narg('kind')::text IS NULL OR kind = sqlc.narg('kind')::text);

-- name: CountFeedbackSince :one
SELECT count(*) FROM feedback
WHERE ip_hash = $1 AND deleted_at IS NULL AND created_at >= $2;

-- name: UpdateFeedbackStatus :one
UPDATE feedback
SET status = $2, updated_at = now()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteFeedback :exec
UPDATE feedback SET deleted_at = now(), updated_at = now()
WHERE id = $1 AND deleted_at IS NULL;
