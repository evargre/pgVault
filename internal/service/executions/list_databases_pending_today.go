package executions

import (
	"context"
	"time"

	"pgvault/internal/database/dbgen"
)

func (s *Service) ListDatabasesPendingToday(
	ctx context.Context,
) ([]dbgen.ExecutionsServiceListDatabasesPendingTodayRow, error) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	tomorrowStart := todayStart.AddDate(0, 0, 1)

	return s.dbgen.ExecutionsServiceListDatabasesPendingToday(
		ctx,
		dbgen.ExecutionsServiceListDatabasesPendingTodayParams{
			TodayStart: todayStart, TomorrowStart: tomorrowStart,
		},
	)
}
