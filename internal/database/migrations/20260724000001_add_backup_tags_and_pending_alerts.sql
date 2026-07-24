-- +goose Up
ALTER TABLE backups ADD COLUMN tag TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_executions_started_at ON executions(started_at DESC);
CREATE INDEX IF NOT EXISTS idx_restorations_started_at ON restorations(started_at DESC);
CREATE INDEX IF NOT EXISTS idx_backups_tag ON backups(tag) WHERE tag <> '';

ALTER TABLE webhooks DROP CONSTRAINT webhooks_event_type_check;
ALTER TABLE webhooks ADD CONSTRAINT webhooks_event_type_check CHECK (event_type IN (
  'database_healthy', 'database_unhealthy',
  'destination_healthy', 'destination_unhealthy',
  'execution_success', 'execution_failed',
  'daily_tasks_completed',
  'backup_pending'
));

CREATE TABLE notification_pending_backup_events (
  webhook_id UUID NOT NULL REFERENCES webhooks(id) ON DELETE CASCADE,
  database_id UUID NOT NULL REFERENCES databases(id) ON DELETE CASCADE,
  event_date DATE NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (webhook_id, database_id, event_date)
);

-- +goose Down
DROP TABLE notification_pending_backup_events;

ALTER TABLE webhooks DROP CONSTRAINT webhooks_event_type_check;
ALTER TABLE webhooks ADD CONSTRAINT webhooks_event_type_check CHECK (event_type IN (
  'database_healthy', 'database_unhealthy',
  'destination_healthy', 'destination_unhealthy',
  'execution_success', 'execution_failed',
  'daily_tasks_completed'
));

DROP INDEX IF EXISTS idx_backups_tag;
DROP INDEX IF EXISTS idx_restorations_started_at;
DROP INDEX IF EXISTS idx_executions_started_at;
ALTER TABLE backups DROP COLUMN tag;
