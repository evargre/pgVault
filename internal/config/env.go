package config

import (
	"sync"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Env struct {
	PGVAULT_ENCRYPTION_KEY       string `env:"PGVAULT_ENCRYPTION_KEY,required"`
	PGVAULT_POSTGRES_CONN_STRING string `env:"PGVAULT_POSTGRES_CONN_STRING,required"`
	PGVAULT_LISTEN_HOST          string `env:"PGVAULT_LISTEN_HOST" envDefault:"0.0.0.0"`
	PGVAULT_LISTEN_PORT          string `env:"PGVAULT_LISTEN_PORT" envDefault:"8085"`
	PGVAULT_PATH_PREFIX          string `env:"PGVAULT_PATH_PREFIX" envDefault:""`
}

var (
	getEnvRes  Env
	getEnvErr  error
	getEnvOnce sync.Once
)

// GetEnv returns the environment variables.
//
// If there is an error, it will log it and exit the program.
func GetEnv(disableLogs ...bool) (Env, error) {
	getEnvOnce.Do(func() {
		_ = godotenv.Load()

		parsedEnv, err := env.ParseAs[Env]()
		if err != nil {
			getEnvErr = err
			return
		}

		if err := validateEnv(parsedEnv); err != nil {
			getEnvErr = err
			return
		}

		getEnvRes = parsedEnv
	})

	return getEnvRes, getEnvErr
}
