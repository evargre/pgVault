package databases

import (
	"context"

	"pgvault/internal/database/dbgen"
)

func (s *Service) GetDatabasesQty(
	ctx context.Context,
) (dbgen.DatabasesServiceGetDatabasesQtyRow, error) {
	return s.dbgen.DatabasesServiceGetDatabasesQty(ctx)
}
