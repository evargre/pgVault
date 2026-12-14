-- name: BackupsServiceGetBackupDetails :one
SELECT
  backups.*,
  databases.name AS database_name,
  destinations.name AS destination_name
FROM backups
LEFT JOIN databases ON databases.id = backups.database_id
LEFT JOIN destinations ON destinations.id = backups.destination_id
WHERE backups.id = @id;
