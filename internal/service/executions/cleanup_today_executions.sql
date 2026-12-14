-- name: ExecutionsServiceListTodayCleanupCandidates :many
WITH successful_executions AS (
  SELECT executions.id,
    ROW_NUMBER() OVER (
      PARTITION BY COALESCE(backups.database_id, backups.id)
      ORDER BY executions.started_at DESC, executions.id DESC
    ) AS database_position
  FROM executions
  INNER JOIN backups ON backups.id = executions.backup_id
  WHERE executions.status = 'success'
    AND executions.started_at >= sqlc.arg('today_start')::TIMESTAMPTZ
    AND executions.started_at < sqlc.arg('tomorrow_start')::TIMESTAMPTZ
)
SELECT executions.id
FROM executions
WHERE executions.status = 'failed'
  AND executions.started_at >= sqlc.arg('today_start')::TIMESTAMPTZ
  AND executions.started_at < sqlc.arg('tomorrow_start')::TIMESTAMPTZ
UNION ALL
SELECT successful_executions.id
FROM successful_executions
WHERE successful_executions.database_position > 1;
