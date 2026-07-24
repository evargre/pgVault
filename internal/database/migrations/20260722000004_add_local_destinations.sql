-- +goose Up
ALTER TABLE destinations
  ADD COLUMN type TEXT NOT NULL DEFAULT 's3',
  ADD COLUMN local_path TEXT;

ALTER TABLE destinations
  ADD CONSTRAINT destinations_type_check CHECK (type IN ('s3', 'local')),
  ADD CONSTRAINT destinations_local_path_check CHECK (
    (type = 's3' AND local_path IS NULL) OR
    (type = 'local' AND local_path IS NOT NULL)
  );

-- +goose Down

ALTER TABLE destinations
  DROP CONSTRAINT destinations_local_path_check,
  DROP CONSTRAINT destinations_type_check,
  DROP COLUMN local_path,
  DROP COLUMN type;
