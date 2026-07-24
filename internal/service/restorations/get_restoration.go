package restorations

import (
	"context"

	"pgvault/internal/database/dbgen"
	"github.com/google/uuid"
)

func (s *Service) GetRestoration(
	ctx context.Context, restorationID uuid.UUID,
) (dbgen.RestorationsServiceGetRestorationRow, error) {
	return s.dbgen.RestorationsServiceGetRestoration(ctx, restorationID)
}
