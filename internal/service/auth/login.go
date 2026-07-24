package auth

import (
	"context"
	"fmt"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/util/cryptoutil"
	"github.com/google/uuid"
	"github.com/pquerna/otp/totp"
)

func (s *Service) Login(
	ctx context.Context, email, password, totpCode, ip, userAgent string,
) (dbgen.AuthServiceLoginCreateSessionRow, error) {
	user, err := s.dbgen.AuthServiceLoginGetUserByEmail(ctx, dbgen.AuthServiceLoginGetUserByEmailParams{Email: email, EncryptionKey: s.env.PGVAULT_ENCRYPTION_KEY})
	if err != nil {
		return dbgen.AuthServiceLoginCreateSessionRow{}, err
	}

	if err := cryptoutil.VerifyBcryptHash(password, user.Password); err != nil {
		return dbgen.AuthServiceLoginCreateSessionRow{}, fmt.Errorf("invalid password")
	}

	if user.TotpEnabled {
		if !totp.Validate(totpCode, user.DecryptedTotpSecret) {
			return dbgen.AuthServiceLoginCreateSessionRow{}, fmt.Errorf("invalid authenticator code")
		}
	}

	session, err := s.dbgen.AuthServiceLoginCreateSession(
		ctx, dbgen.AuthServiceLoginCreateSessionParams{
			UserID:        user.ID,
			Ip:            ip,
			UserAgent:     userAgent,
			Token:         uuid.NewString(),
			EncryptionKey: s.env.PGVAULT_ENCRYPTION_KEY,
		},
	)
	if err != nil {
		return dbgen.AuthServiceLoginCreateSessionRow{}, err
	}

	return session, nil
}
