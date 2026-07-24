package destinations

import (
	"context"

	"pgvault/internal/database/dbgen"
)

func (s *Service) GetAllDestinations(
	ctx context.Context,
) ([]dbgen.DestinationsServiceGetAllDestinationsRow, error) {
	return s.dbgen.DestinationsServiceGetAllDestinations(
		ctx, s.env.PGVAULT_ENCRYPTION_KEY,
	)
}
