package restorations

import (
	"pgvault/internal/database/dbgen"
	"pgvault/internal/integration"
	"pgvault/internal/service/databases"
	"pgvault/internal/service/destinations"
	"pgvault/internal/service/executions"
)

type Service struct {
	dbgen               *dbgen.Queries
	ints                *integration.Integration
	executionsService   *executions.Service
	databasesService    *databases.Service
	destinationsService *destinations.Service
}

func New(
	dbgen *dbgen.Queries, ints *integration.Integration,
	executionsService *executions.Service, databasesService *databases.Service,
	destinationsService *destinations.Service,
) *Service {
	return &Service{
		dbgen:               dbgen,
		ints:                ints,
		executionsService:   executionsService,
		databasesService:    databasesService,
		destinationsService: destinationsService,
	}
}
