package users

import (
	"context"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/util/cryptoutil"
)

func (s *Service) CreateUser(
	ctx context.Context, params dbgen.UsersServiceCreateUserParams,
) (dbgen.User, error) {
	hash, err := cryptoutil.CreateBcryptHash(params.Password)
	if err != nil {
		return dbgen.User{}, err
	}
	params.Password = hash

	return s.dbgen.UsersServiceCreateUser(ctx, params)
}
