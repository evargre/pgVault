package backups

import (
	"context"
	"fmt"
	"time"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/validate"
	"github.com/google/uuid"
)

type BulkUpdateParams struct {
	BackupIDs        []uuid.UUID
	ApplySchedule    bool
	CronExpression   string
	TimeZone         string
	ApplyRetention   bool
	RetentionDays    int16
	ApplyDestination bool
	DestinationID    uuid.NullUUID
}

func (s *Service) syncBulkJobs(rows []dbgen.BackupsServiceBulkUpdateRow) error {
	for _, backup := range rows {
		var err error
		if backup.IsActive {
			err = s.jobUpsert(backup.ID, backup.TimeZone, backup.CronExpression)
		} else {
			err = s.jobRemove(backup.ID)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) BulkSetActive(ctx context.Context, ids []uuid.UUID, active bool) error {
	rows, err := s.dbgen.BackupsServiceBulkSetActive(ctx, dbgen.BackupsServiceBulkSetActiveParams{BackupIds: ids, IsActive: active})
	if err != nil {
		return err
	}
	converted := make([]dbgen.BackupsServiceBulkUpdateRow, 0, len(rows))
	for _, row := range rows {
		converted = append(converted, dbgen.BackupsServiceBulkUpdateRow{ID: row.ID, IsActive: row.IsActive, CronExpression: row.CronExpression, TimeZone: row.TimeZone})
	}
	return s.syncBulkJobs(converted)
}

func (s *Service) BulkUpdate(ctx context.Context, params BulkUpdateParams) error {
	if params.ApplySchedule && !validate.CronExpression(params.CronExpression) {
		return fmt.Errorf("invalid cron expression")
	}
	if params.ApplyRetention && params.RetentionDays < 0 {
		return fmt.Errorf("retention cannot be negative")
	}
	rows, err := s.dbgen.BackupsServiceBulkUpdate(ctx, dbgen.BackupsServiceBulkUpdateParams{
		BackupIds: params.BackupIDs, ApplySchedule: params.ApplySchedule, CronExpression: params.CronExpression,
		TimeZone: params.TimeZone, ApplyRetention: params.ApplyRetention, RetentionDays: params.RetentionDays,
		ApplyDestination: params.ApplyDestination, DestinationID: params.DestinationID,
	})
	if err != nil {
		return err
	}
	return s.syncBulkJobs(rows)
}

func (s *Service) RunMany(ids []uuid.UUID) {
	for _, id := range ids {
		id := id
		go func() { _ = s.executionsService.RunExecution(context.Background(), id) }()
	}
}

func (s *Service) RetryLatestFailedToday(ctx context.Context) (int, error) {
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	ids, err := s.dbgen.BackupsServiceListLatestFailedBackupIDsToday(ctx, dbgen.BackupsServiceListLatestFailedBackupIDsTodayParams{
		TodayStart: start, TomorrowStart: start.AddDate(0, 0, 1),
	})
	if err != nil {
		return 0, err
	}
	s.RunMany(ids)
	return len(ids), nil
}
