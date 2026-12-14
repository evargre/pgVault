-- +goose Up
-- +goose StatementBegin
-- A backup task may now copy a PostgreSQL database, remote files over SFTP,
-- or both. Tasks without a database are file-only.
ALTER TABLE backups
  ALTER COLUMN database_id DROP NOT NULL,
  ADD COLUMN sftp_host TEXT,
  ADD COLUMN sftp_port INTEGER,
  ADD COLUMN sftp_user TEXT,
  ADD COLUMN sftp_auth_type TEXT,
  ADD COLUMN sftp_secret BYTEA,
  ADD COLUMN sftp_host_fingerprint TEXT,
  ADD COLUMN sftp_paths TEXT;

ALTER TABLE backups
  ADD CONSTRAINT backups_source_check CHECK (
    database_id IS NOT NULL OR sftp_host IS NOT NULL
  ),
  ADD CONSTRAINT backups_sftp_port_check CHECK (
    sftp_port IS NULL OR (sftp_port BETWEEN 1 AND 65535)
  ),
  ADD CONSTRAINT backups_sftp_auth_type_check CHECK (
    sftp_auth_type IS NULL OR sftp_auth_type IN ('password', 'key')
  ),
  ADD CONSTRAINT backups_sftp_complete_check CHECK (
    sftp_host IS NULL OR (
      sftp_port IS NOT NULL AND
      sftp_user IS NOT NULL AND
      sftp_auth_type IS NOT NULL AND
      sftp_secret IS NOT NULL AND
      sftp_paths IS NOT NULL
    )
  );
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE backups
  DROP CONSTRAINT backups_sftp_complete_check,
  DROP CONSTRAINT backups_sftp_auth_type_check,
  DROP CONSTRAINT backups_sftp_port_check,
  DROP CONSTRAINT backups_source_check;

DELETE FROM backups WHERE database_id IS NULL;

ALTER TABLE backups
  DROP COLUMN sftp_paths,
  DROP COLUMN sftp_host_fingerprint,
  DROP COLUMN sftp_secret,
  DROP COLUMN sftp_auth_type,
  DROP COLUMN sftp_user,
  DROP COLUMN sftp_port,
  DROP COLUMN sftp_host,
  ALTER COLUMN database_id SET NOT NULL;
-- +goose StatementEnd
