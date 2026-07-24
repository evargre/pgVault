package executions

import (
	"context"
	"sync"

	"pgvault/internal/config"
	"pgvault/internal/database/dbgen"
	"pgvault/internal/integration"
	"pgvault/internal/service/webhooks"
	"github.com/google/uuid"
)

type Service struct {
	env             config.Env
	dbgen           *dbgen.Queries
	ints            *integration.Integration
	webhooksService *webhooks.Service
	runningMu       sync.Mutex
	runningCancels  map[uuid.UUID]context.CancelFunc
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
		runningCancels:  make(map[uuid.UUID]context.CancelFunc),
	}
}
