package executions

import (
	"context"
	"time"

	"pgvault/internal/database/dbgen"
)

type OperationalMetrics struct {
	AverageDurationSeconds float64
	AverageSpeedBytes      float64
	GeneratedBytes         int64
	AverageDailyGrowth     int64
	DailyGrowth            []dbgen.ExecutionsServiceGetDailyGrowthRow
	DatabasePerformance    []dbgen.ExecutionsServiceGetDatabasePerformanceRow
}

func (s *Service) GetOperationalMetrics(ctx context.Context) (OperationalMetrics, error) {
	now := time.Now()
	end := now.AddDate(0, 0, 1)
	start := now.AddDate(0, 0, -13)
	params := dbgen.ExecutionsServiceGetOperationalMetricsParams{PeriodStart: start, PeriodEnd: end}
	totals, err := s.dbgen.ExecutionsServiceGetOperationalMetrics(ctx, params)
	if err != nil {
		return OperationalMetrics{}, err
	}
	daily, err := s.dbgen.ExecutionsServiceGetDailyGrowth(ctx, dbgen.ExecutionsServiceGetDailyGrowthParams{Timezone: now.Location().String(), PeriodStart: start, PeriodEnd: end})
	if err != nil {
		return OperationalMetrics{}, err
	}
	perDatabase, err := s.dbgen.ExecutionsServiceGetDatabasePerformance(ctx, dbgen.ExecutionsServiceGetDatabasePerformanceParams{PeriodStart: start, PeriodEnd: end})
	if err != nil {
		return OperationalMetrics{}, err
	}
	return OperationalMetrics{
		AverageDurationSeconds: totals.AverageDurationSeconds,
		AverageSpeedBytes:      totals.AverageSpeedBytes,
		GeneratedBytes:         totals.GeneratedBytes,
		AverageDailyGrowth:     totals.GeneratedBytes / 14,
		DailyGrowth:            daily,
		DatabasePerformance:    perDatabase,
	}, nil
}
