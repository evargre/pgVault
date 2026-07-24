-- name: WebhooksServiceListPendingBackupDatabaseIDs :many
SELECT databases.id
FROM databases
WHERE EXISTS (
  SELECT 1
  FROM backups
  WHERE backups.database_id = databases.id
    AND backups.is_active = TRUE
)
AND NOT EXISTS (
  SELECT 1
  FROM backups
  INNER JOIN executions ON executions.backup_id = backups.id
  WHERE backups.database_id = databases.id
    AND executions.status = 'success'
    AND executions.started_at >= sqlc.arg('today_start')::TIMESTAMPTZ
    AND executions.started_at < sqlc.arg('tomorrow_start')::TIMESTAMPTZ
)
AND NOT EXISTS (
  SELECT 1
  FROM backups
  INNER JOIN executions ON executions.backup_id = backups.id
  WHERE backups.database_id = databases.id
    AND executions.status = 'running'
    AND executions.started_at >= sqlc.arg('today_start')::TIMESTAMPTZ
    AND executions.started_at < sqlc.arg('tomorrow_start')::TIMESTAMPTZ
);

-- name: WebhooksServiceClaimPendingBackupAlert :many
WITH claimed AS (
  INSERT INTO notification_pending_backup_events (webhook_id, database_id, event_date)
  SELECT webhooks.id, sqlc.arg('database_id')::UUID, sqlc.arg('event_date')::DATE
  FROM webhooks
  WHERE webhooks.is_active = TRUE
    AND webhooks.event_type = 'backup_pending'
    AND sqlc.arg('database_id')::UUID = ANY(webhooks.target_ids)
  ON CONFLICT (webhook_id, database_id, event_date) DO NOTHING
  RETURNING webhook_id
)
SELECT webhooks.*
FROM webhooks
INNER JOIN claimed ON claimed.webhook_id = webhooks.id;
