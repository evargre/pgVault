package restorations

import (
	"context"

	"pgvault/internal/database/dbgen"
)

func (s *Service) GetRestorationsQty(
	ctx context.Context,
) (dbgen.RestorationsServiceGetRestorationsQtyRow, error) {
	return s.dbgen.RestorationsServiceGetRestorationsQty(ctx)
}
