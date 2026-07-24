-- +goose Up
-- +goose StatementBegin
ALTER TABLE executions
  ADD COLUMN progress_phase TEXT NOT NULL DEFAULT 'preparing',
  ADD COLUMN progress_bytes BIGINT NOT NULL DEFAULT 0,
  ADD COLUMN progress_total_bytes BIGINT NULL,
  ADD COLUMN progress_updated_at TIMESTAMPTZ NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE executions
  DROP COLUMN progress_updated_at,
  DROP COLUMN progress_total_bytes,
  DROP COLUMN progress_bytes,
  DROP COLUMN progress_phase;
-- +goose StatementEnd
