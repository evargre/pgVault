package users

import (
	"context"

	"pgvault/internal/database/dbgen"
)

func (s *Service) ChangePassword(
	ctx context.Context, params dbgen.UsersServiceChangePasswordParams,
) error {
	return s.dbgen.UsersServiceChangePassword(ctx, params)
}
