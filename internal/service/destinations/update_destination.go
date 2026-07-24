package destinations

import (
	"context"

	"pgvault/internal/database/dbgen"
)

func (s *Service) UpdateDestination(
	ctx context.Context, params dbgen.DestinationsServiceUpdateDestinationParams,
) (dbgen.Destination, error) {
	err := s.TestDestination(params.Type.String, params.LocalPath.String, params.AccessKey.String, params.SecretKey.String, params.Region.String, params.Endpoint.String, params.BucketName.String)
	if err != nil {
		return dbgen.Destination{}, err
	}

	params.EncryptionKey = s.env.PGVAULT_ENCRYPTION_KEY
	dest, err := s.dbgen.DestinationsServiceUpdateDestination(ctx, params)

	_ = s.TestDestinationAndStoreResult(ctx, dest.ID)

	return dest, err
}
