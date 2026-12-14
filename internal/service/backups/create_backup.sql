-- name: BackupsServiceCreateBackup :one
INSERT INTO backups (
  database_id, destination_id, is_local, name, tag, cron_expression, time_zone,
  is_active, dest_dir, retention_days, opt_data_only, opt_schema_only,
  opt_clean, opt_if_exists, opt_create, opt_no_comments,
  sftp_host, sftp_port, sftp_user, sftp_auth_type, sftp_secret,
  sftp_host_fingerprint, sftp_paths
)
VALUES (
  sqlc.narg('database_id')::UUID, @destination_id, @is_local, @name, @tag, @cron_expression, @time_zone,
  @is_active, @dest_dir, @retention_days, @opt_data_only, @opt_schema_only,
  @opt_clean, @opt_if_exists, @opt_create, @opt_no_comments,
  sqlc.narg('sftp_host')::TEXT,
  sqlc.narg('sftp_port')::INTEGER,
  sqlc.narg('sftp_user')::TEXT,
  sqlc.narg('sftp_auth_type')::TEXT,
  pgp_sym_encrypt(sqlc.narg('sftp_secret')::TEXT, sqlc.arg('encryption_key')::TEXT),
  sqlc.narg('sftp_host_fingerprint')::TEXT,
  sqlc.narg('sftp_paths')::TEXT
)
RETURNING *;
