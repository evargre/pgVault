-- name: ExecutionsServiceGetExecutionsQty :one
SELECT
  COUNT(*) AS all,
  COALESCE(SUM(CASE WHEN executions.status = 'running' THEN 1 ELSE 0 END), 0)::INTEGER AS running,
  COALESCE(SUM(CASE WHEN executions.status = 'success' THEN 1 ELSE 0 END), 0)::INTEGER AS success,
  COALESCE(SUM(CASE WHEN executions.status = 'failed' THEN 1 ELSE 0 END), 0)::INTEGER AS failed,
  COUNT(DISTINCT backups.database_id) AS databases_covered,
  COALESCE(SUM(executions.file_size) FILTER (WHERE executions.status = 'success'), 0)::BIGINT AS total_file_size,
  COALESCE(EXTRACT(EPOCH FROM MAX(executions.finished_at) FILTER (WHERE executions.status = 'success')), 0)::BIGINT AS last_success_unix
FROM executions
INNER JOIN backups ON backups.id = executions.backup_id
WHERE executions.status <> 'deleted'
  AND executions.started_at >= sqlc.arg('today_start')::TIMESTAMPTZ
  AND executions.started_at < sqlc.arg('tomorrow_start')::TIMESTAMPTZ;
