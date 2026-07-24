-- name: ExecutionsServiceGetTodayHourlyStats :many
WITH hours AS (
  SELECT generate_series(0, 23)::INTEGER AS hour
)
SELECT
  hours.hour,
  COUNT(executions.id) FILTER (WHERE executions.status = 'success')::INTEGER AS success,
  COUNT(executions.id) FILTER (WHERE executions.status = 'failed')::INTEGER AS failed,
  COUNT(executions.id) FILTER (WHERE executions.status = 'running')::INTEGER AS running
FROM hours
LEFT JOIN executions
  ON EXTRACT(HOUR FROM executions.started_at AT TIME ZONE 'Europe/Madrid')::INTEGER = hours.hour
  AND executions.started_at >= sqlc.arg('today_start')::TIMESTAMPTZ
  AND executions.started_at < sqlc.arg('tomorrow_start')::TIMESTAMPTZ
  AND executions.status <> 'deleted'
GROUP BY hours.hour
ORDER BY hours.hour;
