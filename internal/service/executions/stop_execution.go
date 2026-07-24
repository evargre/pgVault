package executions

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (s *Service) registerRunningExecution(id uuid.UUID, cancel context.CancelFunc) {
	s.runningMu.Lock()
	defer s.runningMu.Unlock()
	s.runningCancels[id] = cancel
}

func (s *Service) unregisterRunningExecution(id uuid.UUID) {
	s.runningMu.Lock()
	defer s.runningMu.Unlock()
	delete(s.runningCancels, id)
}

// StopExecution cancels only the process associated with the requested execution.
func (s *Service) StopExecution(ctx context.Context, id uuid.UUID) error {
	execution, err := s.GetExecution(ctx, id)
	if err != nil {
		return err
	}
	if execution.Status != "running" {
		return fmt.Errorf("execution is not running")
	}
	s.runningMu.Lock()
	cancel, exists := s.runningCancels[id]
	s.runningMu.Unlock()
	if !exists {
		return fmt.Errorf("running process is not available; restart PgVault to clear stale state")
	}
	cancel()
	return nil
}
