package backups

import (
	"pgvault/internal/cron"
	"pgvault/internal/database/dbgen"
	"pgvault/internal/service/executions"
)

type Service struct {
	dbgen             *dbgen.Queries
	cr                *cron.Cron
	executionsService *executions.Service
}

func New(
	dbgen *dbgen.Queries,
	cr *cron.Cron,
	executionsService *executions.Service,
) *Service {
	return &Service{
		dbgen:             dbgen,
		cr:                cr,
		executionsService: executionsService,
	}
}
