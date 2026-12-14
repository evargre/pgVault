package service

import (
	"pgvault/internal/config"
	"pgvault/internal/cron"
	"pgvault/internal/database/dbgen"
	"pgvault/internal/integration"
	"pgvault/internal/service/auth"
	"pgvault/internal/service/backups"
	"pgvault/internal/service/databases"
	"pgvault/internal/service/destinations"
	"pgvault/internal/service/executions"
	"pgvault/internal/service/restorations"
	"pgvault/internal/service/users"
	"pgvault/internal/service/webhooks"
)

type Service struct {
	AuthService         *auth.Service
	BackupsService      *backups.Service
	DatabasesService    *databases.Service
	DestinationsService *destinations.Service
	ExecutionsService   *executions.Service
	UsersService        *users.Service
	RestorationsService *restorations.Service
	WebhooksService     *webhooks.Service
}

func New(
	env config.Env, dbgen *dbgen.Queries,
	cr *cron.Cron, ints *integration.Integration,
) *Service {
	webhooksService := webhooks.New(env, dbgen)
	authService := auth.New(env, dbgen)
	databasesService := databases.New(env, dbgen, ints, webhooksService)
	destinationsService := destinations.New(env, dbgen, ints, webhooksService)
	executionsService := executions.New(env, dbgen, ints, webhooksService)
	usersService := users.New(dbgen)
	backupsService := backups.New(env, dbgen, cr, executionsService)
	restorationsService := restorations.New(
		dbgen, ints, executionsService, databasesService, destinationsService,
	)

	return &Service{
		AuthService:         authService,
		BackupsService:      backupsService,
		DatabasesService:    databasesService,
		DestinationsService: destinationsService,
		ExecutionsService:   executionsService,
		UsersService:        usersService,
		RestorationsService: restorationsService,
		WebhooksService:     webhooksService,
	}
}
