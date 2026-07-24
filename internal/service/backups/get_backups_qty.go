package backups

import (
	"context"

	"pgvault/internal/database/dbgen"
)

func (s *Service) GetBackupsQty(
	ctx context.Context,
) (dbgen.BackupsServiceGetBackupsQtyRow, error) {
	return s.dbgen.BackupsServiceGetBackupsQty(ctx)
}
