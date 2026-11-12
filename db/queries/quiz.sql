-- name: GetChapterQuiz :one
SELECT q.* FROM quizzes q
JOIN chapters c ON c.id = q.chapter_id
JOIN tracks t ON t.id = c.track_id
WHERE t.slug = sqlc.arg('track_slug') AND c.slug = sqlc.arg('chapter_slug')
  AND q.kind = 'chapter_quiz' AND q.published = true
  AND q.deleted_at IS NULL AND c.deleted_at IS NULL AND t.deleted_at IS NULL;

-- name: GetFinalExam :one
SELECT q.* FROM quizzes q
JOIN tracks t ON t.id = q.track_id
WHERE t.slug = sqlc.arg('track_slug')
  AND q.kind = 'final_exam' AND q.published = true
  AND q.deleted_at IS NULL AND t.deleted_at IS NULL;

-- name: ListQuizItems :many
SELECT * FROM quiz_items
WHERE quiz_id = sqlc.arg('quiz_id') AND status = 'published' AND deleted_at IS NULL
ORDER BY position, created_at;

-- name: GetQuizByID :one
SELECT * FROM quizzes WHERE id = sqlc.arg('id') AND deleted_at IS NULL;

-- name: CreateQuizAttempt :one
INSERT INTO quiz_attempts (quiz_id, user_id, score, earned_points, total_points, passed)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: CreateQuizAnswer :one
INSERT INTO quiz_answers (attempt_id, item_id, answer_json, correct, points_awarded)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListAttemptsByUser :many
SELECT * FROM quiz_attempts
WHERE user_id = sqlc.arg('user_id') AND deleted_at IS NULL
ORDER BY submitted_at DESC
LIMIT sqlc.arg('limit_count');

-- name: LatestQuizResults :many
-- Latest attempt per quiz for one user: drives chapter completion + final exam gate.
SELECT DISTINCT ON (a.quiz_id)
       a.quiz_id, a.score, a.passed, a.submitted_at
FROM quiz_attempts a
WHERE a.user_id = sqlc.arg('user_id') AND a.deleted_at IS NULL
ORDER BY a.quiz_id, a.submitted_at DESC;

-- name: CountPassedChapterQuizzes :one
SELECT count(*) FROM (
  SELECT DISTINCT ON (a.quiz_id) a.passed
  FROM quiz_attempts a
  JOIN quizzes q ON q.id = a.quiz_id
  WHERE a.user_id = sqlc.arg('user_id') AND a.deleted_at IS NULL
    AND q.kind = 'chapter_quiz' AND q.track_id = sqlc.arg('track_id')
  ORDER BY a.quiz_id, a.submitted_at DESC
) x WHERE x.passed = true;

-- name: UpsertChapterQuiz :one
INSERT INTO quizzes (track_id, chapter_id, kind, title, pass_threshold, published)
VALUES (sqlc.arg('track_id'), sqlc.arg('chapter_id'), 'chapter_quiz',
        sqlc.arg('title'), sqlc.arg('pass_threshold'), sqlc.arg('published'))
ON CONFLICT (chapter_id) WHERE kind = 'chapter_quiz' AND deleted_at IS NULL
DO UPDATE SET title = EXCLUDED.title, pass_threshold = EXCLUDED.pass_threshold,
              published = EXCLUDED.published, updated_at = now()
RETURNING *;

-- name: UpsertFinalExam :one
INSERT INTO quizzes (track_id, chapter_id, kind, title, pass_threshold, published)
VALUES (sqlc.arg('track_id'), NULL, 'final_exam',
        sqlc.arg('title'), sqlc.arg('pass_threshold'), sqlc.arg('published'))
ON CONFLICT (track_id) WHERE kind = 'final_exam' AND deleted_at IS NULL
DO UPDATE SET title = EXCLUDED.title, pass_threshold = EXCLUDED.pass_threshold,
              published = EXCLUDED.published, updated_at = now()
RETURNING *;

-- name: UpsertQuizItem :one
INSERT INTO quiz_items (quiz_id, kind, prompt_json, answer_json, explanation, points, position, status, content_key)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (quiz_id, content_key) WHERE content_key <> '' AND deleted_at IS NULL
DO UPDATE SET kind = EXCLUDED.kind, prompt_json = EXCLUDED.prompt_json,
              answer_json = EXCLUDED.answer_json, explanation = EXCLUDED.explanation,
              points = EXCLUDED.points, position = EXCLUDED.position,
              status = EXCLUDED.status, updated_at = now()
RETURNING *;

-- name: HasFinalExam :one
SELECT EXISTS (
  SELECT 1 FROM quizzes
  WHERE track_id = sqlc.arg('track_id') AND kind = 'final_exam'
    AND published = true AND deleted_at IS NULL
) AS exists;

-- name: CountChapterQuizzes :one
SELECT count(*) FROM quizzes q
JOIN chapters c ON c.id = q.chapter_id AND c.deleted_at IS NULL AND c.published = true
WHERE q.track_id = sqlc.arg('track_id') AND q.kind = 'chapter_quiz'
  AND q.published = true AND q.deleted_at IS NULL;
