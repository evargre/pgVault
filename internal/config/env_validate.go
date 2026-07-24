package config

import (
	"fmt"

	"pgvault/internal/validate"
)

// validateEnv runs additional validations on the environment variables.
func validateEnv(env Env) error {
	if !validate.ListenHost(env.PGVAULT_LISTEN_HOST) {
		return fmt.Errorf("invalid listen address %s", env.PGVAULT_LISTEN_HOST)
	}

	if !validate.Port(env.PGVAULT_LISTEN_PORT) {
		return fmt.Errorf("invalid listen port %s, valid values are 1-65535", env.PGVAULT_LISTEN_PORT)
	}

	if !validate.PathPrefix(env.PGVAULT_PATH_PREFIX) {
		return fmt.Errorf("invalid path prefix %s, must start with / and not end with / (or be empty)", env.PGVAULT_PATH_PREFIX)
	}

	return nil
}
