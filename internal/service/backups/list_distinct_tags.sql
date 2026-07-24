-- name: BackupsServiceListDistinctTags :many
SELECT DISTINCT tag
FROM backups
WHERE tag <> ''
ORDER BY tag ASC;
