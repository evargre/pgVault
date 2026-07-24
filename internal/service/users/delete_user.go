package users

import (
	"context"
	"database/sql"
	"fmt"

	"pgvault/internal/database/dbgen"
	"github.com/google/uuid"
)

func (s *Service) DeleteUser(ctx context.Context, id, currentUserID uuid.UUID) error {
	_, err := s.dbgen.UsersServiceDeleteUser(ctx, dbgen.UsersServiceDeleteUserParams{
		ID: id, CurrentUserID: currentUserID,
	})
	if err == sql.ErrNoRows {
		return fmt.Errorf("you cannot delete your own account or the last administrator")
	}
	return err
}
