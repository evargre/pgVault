package destinations

import (
	"context"

	"pgvault/internal/database/dbgen"
	"github.com/google/uuid"
)

func (s *Service) GetDestination(
	ctx context.Context, id uuid.UUID,
) (dbgen.DestinationsServiceGetDestinationRow, error) {
	return s.dbgen.DestinationsServiceGetDestination(
		ctx, dbgen.DestinationsServiceGetDestinationParams{
			ID:            id,
			EncryptionKey: s.env.PGVAULT_ENCRYPTION_KEY,
		},
	)
}
