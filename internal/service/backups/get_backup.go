package backups

import (
	"context"

	"pgvault/internal/database/dbgen"
	"github.com/google/uuid"
)

func (s *Service) GetBackup(
	ctx context.Context, id uuid.UUID,
) (dbgen.Backup, error) {
	return s.dbgen.BackupsServiceGetBackup(ctx, id)
}

// GetBackupDetails returns the task with the names of its database and
// destination, for the task detail page.
func (s *Service) GetBackupDetails(
	ctx context.Context, id uuid.UUID,
) (dbgen.BackupsServiceGetBackupDetailsRow, error) {
	return s.dbgen.BackupsServiceGetBackupDetails(ctx, id)
}
