-- +goose Up
-- NolSatu — initial schema
-- Convention: snake_case, uuid PK, timestamps, soft delete, audit fields.

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ============ Identity ============
CREATE TABLE users (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email         text NOT NULL,
  password_hash text NOT NULL,
  display_name  text NOT NULL,
  role          text NOT NULL DEFAULT 'learner',
  is_active     boolean NOT NULL DEFAULT true,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  deleted_at    timestamptz
);
CREATE UNIQUE INDEX users_email_uq ON users (lower(email)) WHERE deleted_at IS NULL;

CREATE TABLE refresh_tokens (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id    uuid NOT NULL REFERENCES users(id),
  token_hash text NOT NULL,
  expires_at timestamptz NOT NULL,
  revoked_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz
);
CREATE UNIQUE INDEX refresh_tokens_hash_uq ON refresh_tokens (token_hash) WHERE deleted_at IS NULL;
CREATE INDEX refresh_tokens_user_idx ON refresh_tokens (user_id);

-- ============ Content ============
CREATE TABLE tracks (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  slug        text NOT NULL,
  title       text NOT NULL,
  tagline     text NOT NULL DEFAULT '',
  description text NOT NULL DEFAULT '',
  language    text NOT NULL,
  position    integer NOT NULL DEFAULT 0,
  status      text NOT NULL DEFAULT 'live',
  published   boolean NOT NULL DEFAULT true,
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now(),
  deleted_at  timestamptz
);
CREATE UNIQUE INDEX tracks_slug_uq ON tracks (slug) WHERE deleted_at IS NULL;

CREATE TABLE chapters (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  track_id    uuid NOT NULL REFERENCES tracks(id),
  slug        text NOT NULL,
  title       text NOT NULL,
  summary     text NOT NULL DEFAULT '',
  content_md  text NOT NULL DEFAULT '',
  position    integer NOT NULL DEFAULT 0,
  published   boolean NOT NULL DEFAULT true,
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now(),
  deleted_at  timestamptz
);
CREATE UNIQUE INDEX chapters_track_slug_uq ON chapters (track_id, slug) WHERE deleted_at IS NULL;
CREATE INDEX chapters_track_pos_idx ON chapters (track_id, position) WHERE deleted_at IS NULL;

-- ============ Submission ============
CREATE TABLE submissions (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      uuid NOT NULL REFERENCES users(id),
  chapter_id   uuid NOT NULL REFERENCES chapters(id),
  output_text  text NOT NULL,
  note         text NOT NULL DEFAULT '',
  status       text NOT NULL DEFAULT 'pending',
  reviewed_by  uuid REFERENCES users(id),
  reviewed_at  timestamptz,
  review_note  text,
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now(),
  deleted_at   timestamptz
);
CREATE INDEX submissions_user_idx ON submissions (user_id, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX submissions_status_idx ON submissions (status, created_at) WHERE deleted_at IS NULL;
CREATE INDEX submissions_chapter_idx ON submissions (chapter_id) WHERE deleted_at IS NULL;

CREATE TABLE submission_files (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  submission_id uuid NOT NULL REFERENCES submissions(id),
  bucket_key    text NOT NULL,
  filename      text NOT NULL,
  mime          text NOT NULL,
  size_bytes    bigint NOT NULL,
  sha256        text NOT NULL DEFAULT '',
  created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX submission_files_submission_idx ON submission_files (submission_id);

-- Daily submission quota is derived from submissions.created_at, but a
-- partial index keeps the COUNT cheap.
CREATE INDEX submissions_user_day_idx ON submissions (user_id, created_at) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS submission_files;
DROP TABLE IF EXISTS submissions;
DROP TABLE IF EXISTS chapters;
DROP TABLE IF EXISTS tracks;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS users;
