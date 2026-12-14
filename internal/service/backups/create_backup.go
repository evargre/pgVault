package backups

import (
	"context"
	"fmt"
	"strings"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/integration/sftp"
	"pgvault/internal/validate"
)

func (s *Service) CreateBackup(
	ctx context.Context, params dbgen.BackupsServiceCreateBackupParams,
) (dbgen.Backup, error) {
	if !validate.CronExpression(params.CronExpression) {
		return dbgen.Backup{}, fmt.Errorf("invalid cron expression")
	}
	if err := validateSources(params); err != nil {
		return dbgen.Backup{}, err
	}

	params.EncryptionKey = s.env.PGVAULT_ENCRYPTION_KEY
	backup, err := s.dbgen.BackupsServiceCreateBackup(ctx, params)
	if err != nil {
		return backup, err
	}

	if !backup.IsActive {
		return backup, s.jobRemove(backup.ID)
	}

	return backup, s.jobUpsert(backup.ID, backup.TimeZone, backup.CronExpression)
}

// validateSources checks that the task copies a database, SFTP files, or both,
// and that the SFTP part is complete.
func validateSources(params dbgen.BackupsServiceCreateBackupParams) error {
	hasSFTP := params.SftpHost.Valid
	if !params.DatabaseID.Valid && !hasSFTP {
		return fmt.Errorf("select at least one database or configure SFTP files")
	}
	if !hasSFTP {
		return nil
	}
	if strings.TrimSpace(params.SftpHost.String) == "" {
		return fmt.Errorf("SFTP host is required")
	}
	if !params.SftpPort.Valid || params.SftpPort.Int32 < 1 || params.SftpPort.Int32 > 65535 {
		return fmt.Errorf("SFTP port must be between 1 and 65535")
	}
	if strings.TrimSpace(params.SftpUser.String) == "" {
		return fmt.Errorf("SFTP user is required")
	}
	if params.SftpAuthType.String != sftp.AuthTypePassword && params.SftpAuthType.String != sftp.AuthTypeKey {
		return fmt.Errorf("SFTP authentication must be a password or a private key")
	}
	if params.SftpSecret.String == "" {
		return fmt.Errorf("SFTP password or private key is required")
	}
	if len(sftp.SplitPaths(params.SftpPaths.String)) == 0 {
		return fmt.Errorf("add at least one remote path to copy")
	}
	for _, p := range sftp.SplitPaths(params.SftpPaths.String) {
		if !strings.HasPrefix(p, "/") && !strings.HasPrefix(p, "C:") && !strings.HasPrefix(p, "/C:") {
			return fmt.Errorf("remote path %q must be absolute", p)
		}
	}
	return nil
}
