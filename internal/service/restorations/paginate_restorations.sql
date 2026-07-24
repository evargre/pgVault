-- name: RestorationsServicePaginateRestorationsCount :one
SELECT COUNT(restorations.*)
FROM restorations
INNER JOIN executions ON executions.id = restorations.execution_id
INNER JOIN backups ON backups.id = executions.backup_id
LEFT JOIN databases ON databases.id = restorations.database_id
WHERE
(
  sqlc.narg('execution_id')::UUID IS NULL
  OR restorations.execution_id = sqlc.narg('execution_id')::UUID
)
AND
(
  sqlc.narg('database_id')::UUID IS NULL
  OR restorations.database_id = sqlc.narg('database_id')::UUID
)
AND
(
  sqlc.narg('backup_id')::UUID IS NULL
  OR backups.id = sqlc.narg('backup_id')::UUID
)
AND
(
  sqlc.narg('status_filter')::TEXT IS NULL
  OR sqlc.narg('status_filter')::TEXT = ''
  OR restorations.status = sqlc.narg('status_filter')::TEXT
)
AND
(
  sqlc.narg('period_start')::TIMESTAMPTZ IS NULL
  OR restorations.started_at >= sqlc.narg('period_start')::TIMESTAMPTZ
)
AND
(
  sqlc.narg('period_end')::TIMESTAMPTZ IS NULL
  OR restorations.started_at < sqlc.narg('period_end')::TIMESTAMPTZ
);

-- name: RestorationsServicePaginateRestorations :many
SELECT
  restorations.*,
  databases.name AS database_name,
  backups.name AS backup_name
FROM restorations
INNER JOIN executions ON executions.id = restorations.execution_id
INNER JOIN backups ON backups.id = executions.backup_id
LEFT JOIN databases ON databases.id = restorations.database_id
WHERE
(
  sqlc.narg('execution_id')::UUID IS NULL
  OR restorations.execution_id = sqlc.narg('execution_id')::UUID
)
AND
(
  sqlc.narg('database_id')::UUID IS NULL
  OR restorations.database_id = sqlc.narg('database_id')::UUID
)
AND
(
  sqlc.narg('backup_id')::UUID IS NULL
  OR backups.id = sqlc.narg('backup_id')::UUID
)
AND
(
  sqlc.narg('status_filter')::TEXT IS NULL
  OR sqlc.narg('status_filter')::TEXT = ''
  OR restorations.status = sqlc.narg('status_filter')::TEXT
)
AND
(
  sqlc.narg('period_start')::TIMESTAMPTZ IS NULL
  OR restorations.started_at >= sqlc.narg('period_start')::TIMESTAMPTZ
)
AND
(
  sqlc.narg('period_end')::TIMESTAMPTZ IS NULL
  OR restorations.started_at < sqlc.narg('period_end')::TIMESTAMPTZ
)
ORDER BY restorations.started_at DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');
