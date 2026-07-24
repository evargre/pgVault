-- name: ExecutionsServicePaginateExecutionsCount :one
SELECT COUNT(executions.*)
FROM executions
INNER JOIN backups ON backups.id = executions.backup_id
INNER JOIN databases ON databases.id = backups.database_id
LEFT JOIN destinations ON destinations.id = backups.destination_id
WHERE
executions.status <> 'deleted'
AND
(
  sqlc.narg('period_start')::TIMESTAMPTZ IS NULL
  OR executions.started_at >= sqlc.narg('period_start')::TIMESTAMPTZ
)
AND
(
  sqlc.narg('period_end')::TIMESTAMPTZ IS NULL
  OR executions.started_at < sqlc.narg('period_end')::TIMESTAMPTZ
)
AND
(
  sqlc.narg('status_filter')::TEXT IS NULL
  OR sqlc.narg('status_filter')::TEXT = ''
  OR executions.status = sqlc.narg('status_filter')::TEXT
)
AND
(
  sqlc.narg('tag')::TEXT IS NULL
  OR sqlc.narg('tag')::TEXT = ''
  OR backups.tag = sqlc.narg('tag')::TEXT
)
AND
(
  sqlc.narg('backup_id')::UUID IS NULL
  OR backups.id = sqlc.narg('backup_id')::UUID
)
AND
(
  sqlc.narg('database_id')::UUID IS NULL
  OR databases.id = sqlc.narg('database_id')::UUID
)
AND
(
  sqlc.narg('destination_id')::UUID IS NULL
  OR destinations.id = sqlc.narg('destination_id')::UUID
);

-- name: ExecutionsServicePaginateExecutions :many
SELECT
  executions.*,
  backups.name AS backup_name,
  backups.tag AS backup_tag,
  databases.name AS database_name,
  databases.pg_version AS database_pg_version,
  destinations.name AS destination_name,
  backups.is_local AS backup_is_local
FROM executions
INNER JOIN backups ON backups.id = executions.backup_id
INNER JOIN databases ON databases.id = backups.database_id
LEFT JOIN destinations ON destinations.id = backups.destination_id
WHERE
executions.status <> 'deleted'
AND
(
  sqlc.narg('period_start')::TIMESTAMPTZ IS NULL
  OR executions.started_at >= sqlc.narg('period_start')::TIMESTAMPTZ
)
AND
(
  sqlc.narg('period_end')::TIMESTAMPTZ IS NULL
  OR executions.started_at < sqlc.narg('period_end')::TIMESTAMPTZ
)
AND
(
  sqlc.narg('status_filter')::TEXT IS NULL
  OR sqlc.narg('status_filter')::TEXT = ''
  OR executions.status = sqlc.narg('status_filter')::TEXT
)
AND
(
  sqlc.narg('tag')::TEXT IS NULL
  OR sqlc.narg('tag')::TEXT = ''
  OR backups.tag = sqlc.narg('tag')::TEXT
)
AND
(
  sqlc.narg('backup_id')::UUID IS NULL
  OR backups.id = sqlc.narg('backup_id')::UUID
)
AND
(
  sqlc.narg('database_id')::UUID IS NULL
  OR databases.id = sqlc.narg('database_id')::UUID
)
AND
(
  sqlc.narg('destination_id')::UUID IS NULL
  OR destinations.id = sqlc.narg('destination_id')::UUID
)
ORDER BY executions.started_at DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');
