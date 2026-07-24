package webhooks

import (
	"context"
	"time"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/logger"
	"golang.org/x/sync/errgroup"
)

// RunPendingBackupAlerts notifies configured webhooks once per day for each
// active database that still lacks a successful backup today.
func (s *Service) RunPendingBackupAlerts() {
	go func() {
		ctx := context.Background()
		now := time.Now()
		todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		tomorrowStart := todayStart.AddDate(0, 0, 1)

		databaseIDs, err := s.dbgen.WebhooksServiceListPendingBackupDatabaseIDs(
			ctx, dbgen.WebhooksServiceListPendingBackupDatabaseIDsParams{
				TodayStart: todayStart, TomorrowStart: tomorrowStart,
			},
		)
		if err != nil {
			logger.Error("error listing pending backup databases", logger.KV{"error": err})
			return
		}
		if len(databaseIDs) == 0 {
			return
		}

		eg, sendCtx := errgroup.WithContext(ctx)
		eg.SetLimit(5)
		for _, databaseID := range databaseIDs {
			databaseID := databaseID
			eg.Go(func() error {
				webhooks, err := s.dbgen.WebhooksServiceClaimPendingBackupAlert(
					sendCtx, dbgen.WebhooksServiceClaimPendingBackupAlertParams{
						DatabaseID: databaseID,
						EventDate:  todayStart,
					},
				)
				if err != nil {
					logger.Error("error claiming pending backup alert", logger.KV{
						"database_id": databaseID,
						"error":       err,
					})
					return nil
				}

				for _, webhook := range webhooks {
					webhook := webhook
					if err := s.SendWebhookRequest(sendCtx, webhook); err != nil {
						logger.Error("error sending pending backup alert", logger.KV{
							"webhook_id":  webhook.ID,
							"database_id": databaseID,
							"error":       err.Error(),
						})
					}
				}
				return nil
			})
		}
		_ = eg.Wait()
	}()
}
