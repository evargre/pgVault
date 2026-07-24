-- name: BackupsServiceBulkSetActive :many
UPDATE backups
SET is_active = sqlc.arg('is_active')::BOOLEAN
WHERE id = ANY(sqlc.arg('backup_ids')::UUID[])
RETURNING id, is_active, cron_expression, time_zone;

-- name: BackupsServiceBulkUpdate :many
UPDATE backups
SET
  cron_expression = CASE WHEN sqlc.arg('apply_schedule')::BOOLEAN THEN sqlc.arg('cron_expression')::TEXT ELSE cron_expression END,
  time_zone = CASE WHEN sqlc.arg('apply_schedule')::BOOLEAN THEN sqlc.arg('time_zone')::TEXT ELSE time_zone END,
  retention_days = CASE WHEN sqlc.arg('apply_retention')::BOOLEAN THEN sqlc.arg('retention_days')::SMALLINT ELSE retention_days END,
  destination_id = CASE WHEN sqlc.arg('apply_destination')::BOOLEAN THEN sqlc.narg('destination_id')::UUID ELSE destination_id END,
  is_local = CASE WHEN sqlc.arg('apply_destination')::BOOLEAN THEN FALSE ELSE is_local END
WHERE id = ANY(sqlc.arg('backup_ids')::UUID[])
RETURNING id, is_active, cron_expression, time_zone;

-- name: BackupsServiceListLatestFailedBackupIDsToday :many
SELECT latest.backup_id FROM (
  SELECT DISTINCT ON (executions.backup_id) executions.backup_id, executions.status
  FROM executions
  WHERE executions.started_at >= sqlc.arg('today_start')::TIMESTAMPTZ
    AND executions.started_at < sqlc.arg('tomorrow_start')::TIMESTAMPTZ
    AND executions.status <> 'deleted'
  ORDER BY executions.backup_id, executions.started_at DESC
) latest
WHERE latest.status = 'failed';

-- name: BackupsServiceExportConfigurations :many
SELECT backups.*, databases.name AS database_name, destinations.name AS destination_name
FROM backups
INNER JOIN databases ON databases.id = backups.database_id
LEFT JOIN destinations ON destinations.id = backups.destination_id
ORDER BY backups.created_at;

-- name: BackupsServiceFindDatabaseIDByName :one
SELECT id FROM databases WHERE name = @name;

-- name: BackupsServiceFindDestinationIDByName :one
SELECT id FROM destinations WHERE name = @name;
