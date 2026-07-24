-- name: ExecutionsServiceListDatabasesPendingToday :many
SELECT
  databases.id,
  databases.name AS database_name,
  COALESCE((
    SELECT backups.id
    FROM backups
    WHERE backups.database_id = databases.id
      AND backups.is_active = TRUE
    ORDER BY backups.created_at DESC
    LIMIT 1
  ), '00000000-0000-0000-0000-000000000000'::UUID) AS backup_id,
  CASE WHEN EXISTS (
    SELECT 1
    FROM backups
    INNER JOIN executions ON executions.backup_id = backups.id
    WHERE backups.database_id = databases.id
      AND executions.status = 'running'
      AND executions.started_at >= sqlc.arg('today_start')::TIMESTAMPTZ
      AND executions.started_at < sqlc.arg('tomorrow_start')::TIMESTAMPTZ
  ) THEN 'running'::TEXT ELSE 'pending'::TEXT END AS backup_status
FROM databases
WHERE NOT EXISTS (
  SELECT 1
  FROM backups
  INNER JOIN executions ON executions.backup_id = backups.id
  WHERE backups.database_id = databases.id
    AND executions.status = 'success'
    AND executions.started_at >= sqlc.arg('today_start')::TIMESTAMPTZ
    AND executions.started_at < sqlc.arg('tomorrow_start')::TIMESTAMPTZ
)
ORDER BY databases.name;
