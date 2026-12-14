package executions

import (
	"archive/zip"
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
	"pgvault/internal/integration/sftp"
	"pgvault/internal/logger"
	"pgvault/internal/util/strutil"
	"pgvault/internal/util/timeutil"
	"github.com/google/uuid"
)

// DumpEntryName is the name of the PostgreSQL dump inside a backup ZIP.
const DumpEntryName = "dump.dump"

// RunExecution runs a backup execution. A backup task may copy a PostgreSQL
// database, remote files over SFTP, or both; the result is always one ZIP.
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

	hasDatabase := back.BackupDatabaseID.Valid
	hasSFTP := back.BackupSftpHost.Valid
	if !hasDatabase && !hasSFTP {
		return fail(fmt.Errorf("backup task has neither a database nor SFTP files to copy"), "")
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

	var pgVersion postgres.PGVersion
	var estimatedSize int64
	if hasDatabase {
		pgVersion, err = s.ints.PGClient.ParseVersion(back.DatabasePgVersion.String)
		if err != nil {
			return fail(err, "")
		}
		if err = s.ints.PGClient.Test(pgVersion, back.DecryptedDatabaseConnectionString); err != nil {
			return fail(err, "")
		}
		size, sizeErr := s.ints.PGClient.DatabaseSize(pgVersion, back.DecryptedDatabaseConnectionString)
		if sizeErr != nil {
			logger.Error("could not estimate backup size", logger.KV{
				"execution_id": ex.ID.String(), "error": sizeErr.Error(),
			})
		} else {
			estimatedSize = size
		}
	}

	var sftpConfig sftp.Config
	if hasSFTP {
		sftpConfig = sftp.Config{
			Host:            back.BackupSftpHost.String,
			Port:            int(back.BackupSftpPort.Int32),
			User:            back.BackupSftpUser.String,
			AuthType:        back.BackupSftpAuthType.String,
			Secret:          back.DecryptedSftpSecret,
			HostFingerprint: back.BackupSftpHostFingerprint.String,
			Paths:           sftp.SplitPaths(back.BackupSftpPaths.String),
		}
		if err = sftp.Test(sftpConfig); err != nil {
			return fail(err, "")
		}
	}

	var processedBytes atomic.Int64
	if hasDatabase {
		setProgress("dumping and uploading", 0, estimatedSize)
	} else {
		setProgress("copying remote files", 0, 0)
	}

	// The ZIP is produced in a goroutine and streamed straight into the
	// storage upload, so nothing is staged in /tmp.
	archiveReader, archiveWriter := io.Pipe()
	var dumpReader io.Reader
	if hasDatabase {
		dumpReader = s.ints.PGClient.Dump(
			pgVersion, back.DecryptedDatabaseConnectionString, postgres.DumpParams{
				DataOnly: back.BackupOptDataOnly, SchemaOnly: back.BackupOptSchemaOnly,
				Clean: back.BackupOptClean, IfExists: back.BackupOptIfExists,
				Create: back.BackupOptCreate, NoComments: back.BackupOptNoComments,
				Context: executionCtx,
			},
		)
	}

	go func() {
		zipWriter := zip.NewWriter(archiveWriter)
		err := writeBackupArchive(executionCtx, zipWriter, archiveArgs{
			dumpReader: dumpReader,
			sftpConfig: sftpConfig, hasSFTP: hasSFTP,
			onDumpProgress: func(processed int64) {
				processedBytes.Store(processed)
				setProgress("dumping and uploading", processed, estimatedSize)
			},
			onFilesProgress: func(copied int64) {
				processedBytes.Store(copied)
				setProgress("copying remote files", copied, 0)
			},
		})
		if err == nil {
			err = zipWriter.Close()
		}
		archiveWriter.CloseWithError(err)
	}()

	date := time.Now().Format(timeutil.LayoutSlashYYYYMMDD)
	file := fmt.Sprintf("dump-%s-%s.zip", time.Now().Format(timeutil.LayoutYYYYMMDDHHMMSS), uuid.NewString())
	path := strutil.CreatePath(false, back.BackupDestDir, date, file)
	hasher := sha256.New()
	uploadReader := io.TeeReader(archiveReader, hasher)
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
		// Unblock the archive goroutine so it can stop.
		_ = archiveReader.CloseWithError(err)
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

type archiveArgs struct {
	// dumpReader streams the pg_dump output; nil when the task has no database.
	dumpReader     io.Reader
	onDumpProgress func(int64)

	// hasSFTP is false when the task does not copy remote files.
	hasSFTP         bool
	sftpConfig      sftp.Config
	onFilesProgress func(int64)
}

// writeBackupArchive writes the PostgreSQL dump (as dump.dump) and/or the
// remote files (under files/) into zipWriter.
func writeBackupArchive(ctx context.Context, zipWriter *zip.Writer, args archiveArgs) error {
	if args.dumpReader != nil {
		reader := postgres.NewProgressReader(args.dumpReader, args.onDumpProgress)
		entry, err := zipWriter.Create(DumpEntryName)
		if err != nil {
			return fmt.Errorf("error creating zip entry for dump: %w", err)
		}
		if _, err := io.Copy(entry, reader); err != nil {
			return fmt.Errorf("error writing dump to zip: %w", err)
		}
	}

	if args.hasSFTP {
		if err := sftp.WriteFiles(ctx, args.sftpConfig, zipWriter, args.onFilesProgress); err != nil {
			return err
		}
	}
	return nil
}
