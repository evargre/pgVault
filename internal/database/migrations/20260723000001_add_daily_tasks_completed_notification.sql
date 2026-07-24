-- +goose Up
ALTER TABLE webhooks DROP CONSTRAINT webhooks_event_type_check;
ALTER TABLE webhooks ADD CONSTRAINT webhooks_event_type_check CHECK (event_type IN (
  'database_healthy', 'database_unhealthy',
  'destination_healthy', 'destination_unhealthy',
  'execution_success', 'execution_failed',
  'daily_tasks_completed'
));

CREATE TABLE notification_daily_events (
  webhook_id UUID NOT NULL REFERENCES webhooks(id) ON DELETE CASCADE,
  event_date DATE NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (webhook_id, event_date)
);

-- +goose Down
DROP TABLE notification_daily_events;
ALTER TABLE webhooks DROP CONSTRAINT webhooks_event_type_check;
ALTER TABLE webhooks ADD CONSTRAINT webhooks_event_type_check CHECK (event_type IN (
  'database_healthy', 'database_unhealthy',
  'destination_healthy', 'destination_unhealthy',
  'execution_success', 'execution_failed'
));
