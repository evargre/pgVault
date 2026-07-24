package auth

import (
	"time"

	"pgvault/internal/config"
	"pgvault/internal/database/dbgen"
)

const (
	maxSessionAge = time.Hour * 12
)

type Service struct {
	env   config.Env
	dbgen *dbgen.Queries
}

func New(env config.Env, dbgen *dbgen.Queries) *Service {
	return &Service{
		env:   env,
		dbgen: dbgen,
	}
}
