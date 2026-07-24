-- +goose Up
ALTER TABLE executions
  ADD COLUMN sha256 TEXT,
  ADD COLUMN integrity_status TEXT NOT NULL DEFAULT 'created'
    CHECK (integrity_status IN ('created', 'verified', 'corrupted')),
  ADD COLUMN verified_at TIMESTAMPTZ,
  ADD COLUMN verification_error TEXT;

-- Existing successful files predate automatic verification.
UPDATE executions SET integrity_status = 'created';

-- +goose Down
ALTER TABLE executions
  DROP COLUMN verification_error,
  DROP COLUMN verified_at,
  DROP COLUMN integrity_status,
  DROP COLUMN sha256;
