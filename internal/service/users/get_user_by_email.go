package users

import (
	"context"

	"pgvault/internal/database/dbgen"
)

func (s *Service) GetUserByEmail(
	ctx context.Context, email string,
) (dbgen.User, error) {
	return s.dbgen.UsersServiceGetUserByEmail(ctx, email)
}
