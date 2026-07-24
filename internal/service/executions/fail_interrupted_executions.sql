-- name: ExecutionsServiceFailInterruptedExecutions :execrows
UPDATE executions
SET
  status = 'failed',
  message = 'Backup interrupted because PgVault restarted',
  finished_at = NOW(),
  progress_phase = 'failed',
  progress_updated_at = NOW()
WHERE status = 'running';
