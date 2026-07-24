-- name: ExecutionsServiceGetFailedExecutionBackupID :one
SELECT backup_id
FROM executions
WHERE id = @execution_id
  AND status = 'failed';
