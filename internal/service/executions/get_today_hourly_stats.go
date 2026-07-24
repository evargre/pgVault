package executions

import (
	"context"
	"time"

	"pgvault/internal/database/dbgen"
)

func (s *Service) GetTodayHourlyStats(ctx context.Context) ([]dbgen.ExecutionsServiceGetTodayHourlyStatsRow, error) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	tomorrowStart := todayStart.AddDate(0, 0, 1)
	return s.dbgen.ExecutionsServiceGetTodayHourlyStats(ctx, dbgen.ExecutionsServiceGetTodayHourlyStatsParams{
		TodayStart: todayStart, TomorrowStart: tomorrowStart,
	})
}
