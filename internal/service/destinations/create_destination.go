package destinations

import (
	"context"

	"pgvault/internal/database/dbgen"
)

func (s *Service) CreateDestination(
	ctx context.Context, params dbgen.DestinationsServiceCreateDestinationParams,
) (dbgen.Destination, error) {
	err := s.TestDestination(params.Type, params.LocalPath.String, params.AccessKey, params.SecretKey, params.Region, params.Endpoint, params.BucketName)
	if err != nil {
		return dbgen.Destination{}, err
	}

	params.EncryptionKey = s.env.PGVAULT_ENCRYPTION_KEY
	dest, err := s.dbgen.DestinationsServiceCreateDestination(ctx, params)

	_ = s.TestDestinationAndStoreResult(ctx, dest.ID)

	return dest, err
}
