-- name: ExecutionsServiceUpdateExecution :one
UPDATE executions
SET
  status = COALESCE(sqlc.narg('status'), status),
  message = COALESCE(sqlc.narg('message'), message),
  path = COALESCE(sqlc.narg('path'), path),
  finished_at = COALESCE(sqlc.narg('finished_at'), finished_at),
  deleted_at = COALESCE(sqlc.narg('deleted_at'), deleted_at),
  file_size = COALESCE(sqlc.narg('file_size'), file_size),
  progress_phase = COALESCE(sqlc.narg('progress_phase'), progress_phase),
  progress_bytes = COALESCE(sqlc.narg('progress_bytes'), progress_bytes),
  progress_total_bytes = COALESCE(sqlc.narg('progress_total_bytes'), progress_total_bytes),
  progress_updated_at = COALESCE(sqlc.narg('progress_updated_at'), progress_updated_at),
  sha256 = COALESCE(sqlc.narg('sha256'), sha256),
  integrity_status = COALESCE(sqlc.narg('integrity_status'), integrity_status),
  verified_at = COALESCE(sqlc.narg('verified_at'), verified_at),
  verification_error = COALESCE(sqlc.narg('verification_error'), verification_error)
WHERE id = @id
RETURNING *;
