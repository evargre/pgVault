package executions

import (
	"context"
	"time"

	"pgvault/internal/database/dbgen"
)

// CleanupTodayExecutions deletes today's failed executions and all but the
// newest successful execution for each database. Running executions are kept.
func (s *Service) CleanupTodayExecutions(ctx context.Context) (int, error) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	tomorrowStart := todayStart.AddDate(0, 0, 1)

	executionIDs, err := s.dbgen.ExecutionsServiceListTodayCleanupCandidates(
		ctx,
		dbgen.ExecutionsServiceListTodayCleanupCandidatesParams{
			TodayStart: todayStart, TomorrowStart: tomorrowStart,
		},
	)
	if err != nil {
		return 0, err
	}

	deleted := 0
	for _, executionID := range executionIDs {
		if err := s.SoftDeleteExecution(ctx, executionID); err != nil {
			return deleted, err
		}
		deleted++
	}
	return deleted, nil
}
