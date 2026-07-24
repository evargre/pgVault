package main

import (
	"context"
	"fmt"

	"pgvault/internal/config"
	"pgvault/internal/cron"
	"pgvault/internal/database"
	"pgvault/internal/database/dbgen"
	"pgvault/internal/integration"
	"pgvault/internal/logger"
	"pgvault/internal/service"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/view"
	"github.com/labstack/echo/v4"
)

func main() {
	env, err := config.GetEnv()
	if err != nil {
		logger.FatalError("error getting environment variables", logger.KV{"error": err})
	}

	pathutil.SetPathPrefix(env.PGVAULT_PATH_PREFIX)

	cr, err := cron.New()
	if err != nil {
		logger.FatalError("error initializing cron scheduler", logger.KV{"error": err})
	}
	cr.Start()
	defer func() {
		if err := cr.Shutdown(); err != nil {
			logger.Error("error shutting down cron scheduler", logger.KV{"error": err})
		}
	}()

	db := database.Connect(env)
	defer func() {
		if err := db.Close(); err != nil {
			logger.Error("error closing database connection", logger.KV{"error": err})
		}
	}()
	dbgen := dbgen.New(db)

	ints := integration.New()
	servs := service.New(env, dbgen, cr, ints)
	interrupted, err := servs.ExecutionsService.FailInterruptedExecutions(context.Background())
	if err != nil {
		logger.FatalError("error reconciling interrupted executions", logger.KV{"error": err})
	}
	if interrupted > 0 {
		logger.Info("interrupted executions marked as failed", logger.KV{"count": interrupted})
	}
	initSchedule(cr, servs)

	app := echo.New()
	app.HideBanner = true
	app.HidePort = true
	view.MountRouter(app, servs)

	address := fmt.Sprintf("%s:%s", env.PGVAULT_LISTEN_HOST, env.PGVAULT_LISTEN_PORT)
	localURL := fmt.Sprintf("http://localhost:%s%s", env.PGVAULT_LISTEN_PORT, pathutil.GetPathPrefix())
	logger.Info("server started at "+localURL, logger.KV{
		"listenHost": env.PGVAULT_LISTEN_HOST,
		"listenPort": env.PGVAULT_LISTEN_PORT,
	})
	if err := app.Start(address); err != nil {
		logger.FatalError("error starting server", logger.KV{"error": err})
	}
}
