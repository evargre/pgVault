package backups

import (
	"context"

	"pgvault/internal/database/dbgen"
)

func (s *Service) GetAllBackups(
	ctx context.Context,
) ([]dbgen.Backup, error) {
	return s.dbgen.BackupsServiceGetAllBackups(ctx)
}
