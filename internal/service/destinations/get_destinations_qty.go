package destinations

import (
	"context"

	"pgvault/internal/database/dbgen"
)

func (s *Service) GetDestinationsQty(
	ctx context.Context,
) (dbgen.DestinationsServiceGetDestinationsQtyRow, error) {
	return s.dbgen.DestinationsServiceGetDestinationsQty(ctx)
}
