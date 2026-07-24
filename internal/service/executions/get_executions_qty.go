package executions

import (
	"context"
	"time"

	"pgvault/internal/database/dbgen"
)

func (s *Service) GetExecutionsQty(
	ctx context.Context,
) (dbgen.ExecutionsServiceGetExecutionsQtyRow, error) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	tomorrowStart := todayStart.AddDate(0, 0, 1)

	return s.dbgen.ExecutionsServiceGetExecutionsQty(
		ctx,
		dbgen.ExecutionsServiceGetExecutionsQtyParams{
			TodayStart:    todayStart,
			TomorrowStart: tomorrowStart,
		},
	)
}
