-- name: WebhooksServiceGetWebhooksToRun :many
SELECT * FROM webhooks
WHERE is_active = true
AND event_type = @event_type
AND @target_id::UUID = ANY(target_ids);

-- name: WebhooksServiceCreateWebhookExecution :one
INSERT INTO webhook_executions (
  webhook_id, req_method, req_headers, req_body,
  res_status, res_headers, res_body, res_duration
)
VALUES (
  @webhook_id, @req_method, @req_headers, @req_body,
  @res_status, @res_headers, @res_body, @res_duration
)
RETURNING *;

-- name: WebhooksServiceClaimDailyTasksCompleted :many
WITH daily_state AS (
  SELECT
    EXISTS (SELECT 1 FROM backups WHERE is_active = TRUE) AS has_active_tasks,
    NOT EXISTS (
      SELECT 1
      FROM backups
      WHERE backups.is_active = TRUE
        AND NOT EXISTS (
          SELECT 1
          FROM executions
          WHERE executions.backup_id = backups.id
            AND executions.status IN ('success', 'failed')
            AND executions.started_at >= sqlc.arg('today_start')::TIMESTAMPTZ
            AND executions.started_at < sqlc.arg('tomorrow_start')::TIMESTAMPTZ
        )
    ) AS all_completed
), claimed AS (
  INSERT INTO notification_daily_events (webhook_id, event_date)
  SELECT webhooks.id, sqlc.arg('event_date')::DATE
  FROM webhooks, daily_state
  WHERE webhooks.is_active = TRUE
    AND webhooks.event_type = 'daily_tasks_completed'
    AND daily_state.has_active_tasks = TRUE
    AND daily_state.all_completed = TRUE
  ON CONFLICT (webhook_id, event_date) DO NOTHING
  RETURNING webhook_id
)
SELECT webhooks.*
FROM webhooks
INNER JOIN claimed ON claimed.webhook_id = webhooks.id;
