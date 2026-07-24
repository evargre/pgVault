package backups

import (
	"context"
	"fmt"

	"pgvault/internal/database/dbgen"
	"github.com/google/uuid"
)

type PortableConfiguration struct {
	Version int            `json:"version"`
	Tasks   []PortableTask `json:"tasks"`
}
type PortableTask struct {
	Name                 string `json:"name"`
	Database             string `json:"database"`
	Destination          string `json:"destination,omitempty"`
	IsLocal              bool   `json:"is_local"`
	DestinationDirectory string `json:"destination_directory"`
	CronExpression       string `json:"cron_expression"`
	TimeZone             string `json:"time_zone"`
	RetentionDays        int16  `json:"retention_days"`
	DataOnly             bool   `json:"data_only"`
	SchemaOnly           bool   `json:"schema_only"`
	Clean                bool   `json:"clean"`
	IfExists             bool   `json:"if_exists"`
	Create               bool   `json:"create"`
	NoComments           bool   `json:"no_comments"`
}

func (s *Service) ExportConfigurations(ctx context.Context) (PortableConfiguration, error) {
	rows, err := s.dbgen.BackupsServiceExportConfigurations(ctx)
	if err != nil {
		return PortableConfiguration{}, err
	}
	out := PortableConfiguration{Version: 1, Tasks: make([]PortableTask, 0, len(rows))}
	for _, row := range rows {
		destination := ""
		if row.DestinationName.Valid {
			destination = row.DestinationName.String
		}
		out.Tasks = append(out.Tasks, PortableTask{Name: row.Name, Database: row.DatabaseName, Destination: destination, IsLocal: row.IsLocal,
			DestinationDirectory: row.DestDir, CronExpression: row.CronExpression, TimeZone: row.TimeZone, RetentionDays: row.RetentionDays,
			DataOnly: row.OptDataOnly, SchemaOnly: row.OptSchemaOnly, Clean: row.OptClean, IfExists: row.OptIfExists, Create: row.OptCreate, NoComments: row.OptNoComments})
	}
	return out, nil
}

func (s *Service) ImportConfigurations(ctx context.Context, cfg PortableConfiguration) (int, error) {
	if cfg.Version != 1 {
		return 0, fmt.Errorf("unsupported configuration version")
	}
	count := 0
	for _, task := range cfg.Tasks {
		databaseID, err := s.dbgen.BackupsServiceFindDatabaseIDByName(ctx, task.Database)
		if err != nil {
			return count, fmt.Errorf("database %q not found: %w", task.Database, err)
		}
		destinationID := uuid.NullUUID{}
		isLocal := task.IsLocal
		if task.Destination != "" {
			id, err := s.dbgen.BackupsServiceFindDestinationIDByName(ctx, task.Destination)
			if err != nil {
				return count, fmt.Errorf("destination %q not found: %w", task.Destination, err)
			}
			destinationID = uuid.NullUUID{UUID: id, Valid: true}
			isLocal = false
		}
		_, err = s.CreateBackup(ctx, dbgen.BackupsServiceCreateBackupParams{DatabaseID: databaseID, DestinationID: destinationID, IsLocal: isLocal,
			Name: task.Name, CronExpression: task.CronExpression, TimeZone: task.TimeZone, IsActive: false, DestDir: task.DestinationDirectory, RetentionDays: task.RetentionDays,
			OptDataOnly: task.DataOnly, OptSchemaOnly: task.SchemaOnly, OptClean: task.Clean, OptIfExists: task.IfExists, OptCreate: task.Create, OptNoComments: task.NoComments})
		if err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}
