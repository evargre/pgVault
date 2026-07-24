package databases

import (
	"context"

	"pgvault/internal/database/dbgen"
)

func (s *Service) GetAllDatabases(
	ctx context.Context,
) ([]dbgen.DatabasesServiceGetAllDatabasesRow, error) {
	return s.dbgen.DatabasesServiceGetAllDatabases(
		ctx, s.env.PGVAULT_ENCRYPTION_KEY,
	)
}
