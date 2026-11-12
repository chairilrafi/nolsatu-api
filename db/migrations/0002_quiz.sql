-- +goose Up
-- Course intro + quiz per chapter + final exam per course.
-- Chapter completion is now derived from quiz attempts; submissions stay as an
-- optional "tugas kode" that is tracked separately.

ALTER TABLE tracks ADD COLUMN intro_md text NOT NULL DEFAULT '';

CREATE TABLE quizzes (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  track_id       uuid NOT NULL REFERENCES tracks(id),
  chapter_id     uuid REFERENCES chapters(id),
  kind           text NOT NULL DEFAULT 'chapter_quiz',
  title          text NOT NULL DEFAULT '',
  pass_threshold integer NOT NULL DEFAULT 80,
  published      boolean NOT NULL DEFAULT true,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now(),
  deleted_at     timestamptz,
  CONSTRAINT quizzes_kind_check CHECK (kind IN ('chapter_quiz', 'final_exam'))
);
CREATE UNIQUE INDEX quizzes_chapter_uq ON quizzes (chapter_id)
  WHERE kind = 'chapter_quiz' AND deleted_at IS NULL;
CREATE UNIQUE INDEX quizzes_track_final_uq ON quizzes (track_id)
  WHERE kind = 'final_exam' AND deleted_at IS NULL;

CREATE TABLE quiz_items (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  quiz_id     uuid NOT NULL REFERENCES quizzes(id),
  kind        text NOT NULL,
  prompt_json jsonb NOT NULL,
  answer_json jsonb NOT NULL,
  explanation text NOT NULL DEFAULT '',
  points      integer NOT NULL DEFAULT 1,
  position    integer NOT NULL DEFAULT 0,
  status      text NOT NULL DEFAULT 'published',
  content_key text NOT NULL DEFAULT '',
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now(),
  deleted_at  timestamptz
);
CREATE INDEX quiz_items_quiz_idx ON quiz_items (quiz_id, position) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX quiz_items_quiz_key_uq ON quiz_items (quiz_id, content_key)
  WHERE content_key <> '' AND deleted_at IS NULL;

CREATE TABLE quiz_attempts (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  quiz_id       uuid NOT NULL REFERENCES quizzes(id),
  user_id       uuid NOT NULL REFERENCES users(id),
  score         integer NOT NULL DEFAULT 0,
  earned_points numeric(6,2) NOT NULL DEFAULT 0,
  total_points  numeric(6,2) NOT NULL DEFAULT 0,
  passed        boolean NOT NULL DEFAULT false,
  started_at    timestamptz NOT NULL DEFAULT now(),
  submitted_at  timestamptz NOT NULL DEFAULT now(),
  deleted_at    timestamptz
);
CREATE INDEX quiz_attempts_user_quiz_idx ON quiz_attempts (user_id, quiz_id, submitted_at DESC)
  WHERE deleted_at IS NULL;

CREATE TABLE quiz_answers (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  attempt_id      uuid NOT NULL REFERENCES quiz_attempts(id),
  item_id         uuid NOT NULL REFERENCES quiz_items(id),
  answer_json     jsonb NOT NULL DEFAULT '{}'::jsonb,
  correct         boolean NOT NULL DEFAULT false,
  points_awarded  numeric(6,2) NOT NULL DEFAULT 0,
  created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX quiz_answers_attempt_idx ON quiz_answers (attempt_id);
CREATE UNIQUE INDEX quiz_answers_attempt_item_uq ON quiz_answers (attempt_id, item_id);

-- +goose Down
DROP TABLE IF EXISTS quiz_answers;
DROP TABLE IF EXISTS quiz_attempts;
DROP TABLE IF EXISTS quiz_items;
DROP TABLE IF EXISTS quizzes;
ALTER TABLE tracks DROP COLUMN IF EXISTS intro_md;
