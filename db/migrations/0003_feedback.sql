-- +goose Up
-- Public feedback / contact messages. Anyone may submit; only admins may read.
-- Soft delete plus a status column so the inbox can be triaged without losing
-- the original message.

CREATE TABLE feedback (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  kind        text NOT NULL DEFAULT 'masukan',
  name        text NOT NULL,
  email       text NOT NULL,
  message     text NOT NULL,
  status      text NOT NULL DEFAULT 'new',
  user_id     uuid REFERENCES users(id),
  ip_hash     text NOT NULL DEFAULT '',
  user_agent  text NOT NULL DEFAULT '',
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now(),
  deleted_at  timestamptz,
  CONSTRAINT feedback_kind_check CHECK (kind IN ('masukan', 'bug', 'materi', 'lainnya')),
  CONSTRAINT feedback_status_check CHECK (status IN ('new', 'read', 'archived'))
);
CREATE INDEX feedback_created_idx ON feedback (created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX feedback_status_idx ON feedback (status, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX feedback_rate_idx ON feedback (ip_hash, created_at DESC) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE feedback;
