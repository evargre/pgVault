package users

import (
	"context"

	"pgvault/internal/database/dbgen"
)

func (s *Service) ListUsers(ctx context.Context) ([]dbgen.UsersServiceListUsersRow, error) {
	return s.dbgen.UsersServiceListUsers(ctx)
}
