package destinations

import (
	"pgvault/internal/config"
	"pgvault/internal/database/dbgen"
	"pgvault/internal/integration"
	"pgvault/internal/service/webhooks"
)

type Service struct {
	env             config.Env
	dbgen           *dbgen.Queries
	ints            *integration.Integration
	webhooksService *webhooks.Service
}

func New(
	env config.Env, dbgen *dbgen.Queries, ints *integration.Integration,
	webhooksService *webhooks.Service,
) *Service {
	return &Service{
		env:             env,
		dbgen:           dbgen,
		ints:            ints,
		webhooksService: webhooksService,
	}
}
