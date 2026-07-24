package executions

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (s *Service) RetryExecution(ctx context.Context, executionID uuid.UUID) error {
	backupID, err := s.dbgen.ExecutionsServiceGetFailedExecutionBackupID(ctx, executionID)
	if err != nil {
		return fmt.Errorf("execution cannot be retried: %w", err)
	}

	return s.RunExecution(ctx, backupID)
}
