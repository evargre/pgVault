package restorations

import (
	"context"

	"pgvault/internal/database/dbgen"
)

func (s *Service) UpdateRestoration(
	ctx context.Context, params dbgen.RestorationsServiceUpdateRestorationParams,
) (dbgen.Restoration, error) {
	return s.dbgen.RestorationsServiceUpdateRestoration(ctx, params)
}
