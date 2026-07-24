package databases

import (
	"context"

	"pgvault/internal/database/dbgen"
)

func (s *Service) CreateDatabase(
	ctx context.Context, params dbgen.DatabasesServiceCreateDatabaseParams,
) (dbgen.Database, error) {
	err := s.TestDatabase(ctx, params.PgVersion, params.ConnectionString)
	if err != nil {
		return dbgen.Database{}, err
	}

	params.EncryptionKey = s.env.PGVAULT_ENCRYPTION_KEY
	db, err := s.dbgen.DatabasesServiceCreateDatabase(ctx, params)

	_ = s.TestDatabaseAndStoreResult(ctx, db.ID)

	return db, err
}
