package executions

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"sync/atomic"
	"time"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/integration/postgres"
	"pgvault/internal/logger"
	"pgvault/internal/util/strutil"
	"pgvault/internal/util/timeutil"
	"github.com/google/uuid"
)

// RunExecution runs a backup execution.
func (s *Service) RunExecution(ctx context.Context, backupID uuid.UUID) error {
	updateExec := func(params dbgen.ExecutionsServiceUpdateExecutionParams) error {
		status := params.Status.String
		if status == "success" {
			params.ProgressPhase = sql.NullString{Valid: true, String: "completed"}
			params.ProgressUpdatedAt = sql.NullTime{Valid: true, Time: time.Now()}
		}
		if status == "failed" {
			params.ProgressPhase = sql.NullString{Valid: true, String: "failed"}
			params.ProgressUpdatedAt = sql.NullTime{Valid: true, Time: time.Now()}
		}
		if _, err := s.dbgen.ExecutionsServiceUpdateExecution(ctx, params); err != nil {
			return err
		}
		if status == "success" {
			s.webhooksService.RunExecutionSuccess(backupID)
		}
		if status == "failed" {
			s.webhooksService.RunExecutionFailed(backupID)
		}
		if status == "success" || status == "failed" {
			s.webhooksService.RunDailyTasksCompleted()
		}
		return nil
	}

	logError := func(err error) {
		logger.Error("error running backup", logger.KV{"backup_id": backupID.String(), "error": err.Error()})
	}

	back, err := s.dbgen.ExecutionsServiceGetBackupData(
		ctx, dbgen.ExecutionsServiceGetBackupDataParams{
			BackupID: backupID, EncryptionKey: s.env.PGVAULT_ENCRYPTION_KEY,
		},
	)
	if err != nil {
		logError(err)
		return err
	}

	ex, err := s.CreateExecution(ctx, dbgen.ExecutionsServiceCreateExecutionParams{
		BackupID: backupID, Status: "running",
	})
	if err != nil {
		logError(err)
		return err
	}

	executionCtx, cancelExecution := context.WithCancel(ctx)
	s.registerRunningExecution(ex.ID, cancelExecution)
	defer s.unregisterRunningExecution(ex.ID)
	defer cancelExecution()

	setProgress := func(phase string, processed, total int64) {
		params := dbgen.ExecutionsServiceUpdateExecutionParams{
			ID:                ex.ID,
			ProgressPhase:     sql.NullString{Valid: true, String: phase},
			ProgressBytes:     sql.NullInt64{Valid: true, Int64: processed},
			ProgressUpdatedAt: sql.NullTime{Valid: true, Time: time.Now()},
		}
		if total > 0 {
			params.ProgressTotalBytes = sql.NullInt64{Valid: true, Int64: total}
		}
		if _, updateErr := s.dbgen.ExecutionsServiceUpdateExecution(ctx, params); updateErr != nil {
			logger.Error("error updating backup progress", logger.KV{
				"execution_id": ex.ID.String(), "error": updateErr.Error(),
			})
		}
	}
	setProgress("connecting", 0, 0)

	fail := func(runErr error, path string) error {
		logError(runErr)
		return updateExec(dbgen.ExecutionsServiceUpdateExecutionParams{
			ID:         ex.ID,
			Status:     sql.NullString{Valid: true, String: "failed"},
			Message:    sql.NullString{Valid: true, String: runErr.Error()},
			Path:       sql.NullString{Valid: path != "", String: path},
			FinishedAt: sql.NullTime{Valid: true, Time: time.Now()},
		})
	}

	isConfiguredLocal := back.DestinationType.Valid && back.DestinationType.String == "local"
	isLocal := back.BackupIsLocal || isConfiguredLocal
	localBasePath := "/backups"
	if isConfiguredLocal {
		localBasePath = back.DestinationLocalPath.String
	}

	if !isLocal {
		if err = s.ints.StorageClient.S3Test(
			back.DecryptedDestinationAccessKey, back.DecryptedDestinationSecretKey,
			back.DestinationRegion.String, back.DestinationEndpoint.String,
			back.DestinationBucketName.String,
		); err != nil {
			return fail(err, "")
		}
	}

	pgVersion, err := s.ints.PGClient.ParseVersion(back.DatabasePgVersion)
	if err != nil {
		return fail(err, "")
	}
	if err = s.ints.PGClient.Test(pgVersion, back.DecryptedDatabaseConnectionString); err != nil {
		return fail(err, "")
	}

	estimatedSize, sizeErr := s.ints.PGClient.DatabaseSize(pgVersion, back.DecryptedDatabaseConnectionString)
	if sizeErr != nil {
		logger.Error("could not estimate backup size", logger.KV{
			"execution_id": ex.ID.String(), "error": sizeErr.Error(),
		})
		estimatedSize = 0
	}
	setProgress("dumping and uploading", 0, estimatedSize)

	var processedBytes atomic.Int64
	dumpReader := s.ints.PGClient.DumpZip(
		pgVersion, back.DecryptedDatabaseConnectionString, postgres.DumpParams{
			DataOnly: back.BackupOptDataOnly, SchemaOnly: back.BackupOptSchemaOnly,
			Clean: back.BackupOptClean, IfExists: back.BackupOptIfExists,
			Create: back.BackupOptCreate, NoComments: back.BackupOptNoComments,
			Context: executionCtx,
			Progress: func(processed int64) {
				processedBytes.Store(processed)
				setProgress("dumping and uploading", processed, estimatedSize)
			},
		},
	)

	date := time.Now().Format(timeutil.LayoutSlashYYYYMMDD)
	file := fmt.Sprintf("dump-%s-%s.zip", time.Now().Format(timeutil.LayoutYYYYMMDDHHMMSS), uuid.NewString())
	path := strutil.CreatePath(false, back.BackupDestDir, date, file)
	hasher := sha256.New()
	uploadReader := io.TeeReader(dumpReader, hasher)
	var fileSize int64
	if isLocal {
		fileSize, err = s.ints.StorageClient.LocalUploadAt(localBasePath, path, uploadReader)
	} else {
		fileSize, err = s.ints.StorageClient.S3Upload(
			back.DecryptedDestinationAccessKey, back.DecryptedDestinationSecretKey,
			back.DestinationRegion.String, back.DestinationEndpoint.String,
			back.DestinationBucketName.String, path, uploadReader,
		)
	}
	if err != nil {
		return fail(err, path)
	}
	checksum := hex.EncodeToString(hasher.Sum(nil))

	logger.Info("backup created successfully", logger.KV{
		"backup_id": backupID.String(), "execution_id": ex.ID.String(),
	})
	return updateExec(dbgen.ExecutionsServiceUpdateExecutionParams{
		ID:              ex.ID,
		Status:          sql.NullString{Valid: true, String: "success"},
		Message:         sql.NullString{Valid: true, String: "Backup created successfully"},
		Path:            sql.NullString{Valid: true, String: path},
		FinishedAt:      sql.NullTime{Valid: true, Time: time.Now()},
		FileSize:        sql.NullInt64{Valid: true, Int64: fileSize},
		Sha256:          sql.NullString{Valid: true, String: checksum},
		IntegrityStatus: sql.NullString{Valid: true, String: "created"},
		ProgressBytes: sql.NullInt64{
			Valid: true, Int64: processedBytes.Load(),
		},
	})
}
