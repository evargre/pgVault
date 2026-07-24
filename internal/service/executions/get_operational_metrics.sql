-- name: ExecutionsServiceGetOperationalMetrics :one
SELECT
  COALESCE(AVG(EXTRACT(EPOCH FROM (finished_at - started_at))) FILTER (WHERE status = 'success' AND finished_at IS NOT NULL), 0)::FLOAT8 AS average_duration_seconds,
  COALESCE(SUM(file_size) FILTER (WHERE status = 'success') / NULLIF(SUM(EXTRACT(EPOCH FROM (finished_at - started_at))) FILTER (WHERE status = 'success' AND finished_at IS NOT NULL AND finished_at > started_at), 0), 0)::FLOAT8 AS average_speed_bytes,
  COALESCE(SUM(file_size) FILTER (WHERE status = 'success'), 0)::BIGINT AS generated_bytes
FROM executions
WHERE started_at >= sqlc.arg('period_start')::TIMESTAMPTZ
  AND started_at < sqlc.arg('period_end')::TIMESTAMPTZ;

-- name: ExecutionsServiceGetDailyGrowth :many
SELECT
  DATE(started_at AT TIME ZONE sqlc.arg('timezone')::TEXT) AS day,
  COALESCE(SUM(file_size), 0)::BIGINT AS generated_bytes
FROM executions
WHERE status = 'success'
  AND started_at >= sqlc.arg('period_start')::TIMESTAMPTZ
  AND started_at < sqlc.arg('period_end')::TIMESTAMPTZ
GROUP BY DATE(started_at AT TIME ZONE sqlc.arg('timezone')::TEXT)
ORDER BY day;

-- name: ExecutionsServiceGetDatabasePerformance :many
SELECT
  databases.name AS database_name,
  COUNT(*)::INTEGER AS executions,
  COALESCE(AVG(EXTRACT(EPOCH FROM (executions.finished_at - executions.started_at))), 0)::FLOAT8 AS average_duration_seconds,
  COALESCE(SUM(executions.file_size) / NULLIF(SUM(EXTRACT(EPOCH FROM (executions.finished_at - executions.started_at))), 0), 0)::FLOAT8 AS average_speed_bytes
FROM executions
INNER JOIN backups ON backups.id = executions.backup_id
INNER JOIN databases ON databases.id = backups.database_id
WHERE executions.status = 'success'
  AND executions.finished_at IS NOT NULL
  AND executions.finished_at > executions.started_at
  AND executions.started_at >= sqlc.arg('period_start')::TIMESTAMPTZ
  AND executions.started_at < sqlc.arg('period_end')::TIMESTAMPTZ
GROUP BY databases.id, databases.name
ORDER BY average_duration_seconds DESC;
