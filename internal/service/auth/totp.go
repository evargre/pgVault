package auth

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image/png"

	"pgvault/internal/database/dbgen"
	"github.com/google/uuid"
	"github.com/pquerna/otp/totp"
)

type TOTPSetup struct {
	Secret string
	URL    string
	QRCode string
}

func (s *Service) CreateTOTPSetup(ctx context.Context, userID uuid.UUID, email string) (TOTPSetup, error) {
	key, err := totp.Generate(totp.GenerateOpts{Issuer: "PgVault", AccountName: email})
	if err != nil {
		return TOTPSetup{}, err
	}
	if err := s.dbgen.AuthServiceSetTOTPSecret(ctx, dbgen.AuthServiceSetTOTPSecretParams{
		Secret: key.Secret(), EncryptionKey: s.env.PGVAULT_ENCRYPTION_KEY, UserID: userID,
	}); err != nil {
		return TOTPSetup{}, err
	}
	image, err := key.Image(256, 256)
	if err != nil {
		return TOTPSetup{}, err
	}
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, image); err != nil {
		return TOTPSetup{}, err
	}
	return TOTPSetup{Secret: key.Secret(), URL: key.URL(), QRCode: "data:image/png;base64," + base64.StdEncoding.EncodeToString(buffer.Bytes())}, nil
}

func (s *Service) ValidateTOTP(ctx context.Context, userID uuid.UUID, code string) (bool, error) {
	data, err := s.dbgen.AuthServiceGetTOTPData(ctx, dbgen.AuthServiceGetTOTPDataParams{UserID: userID, EncryptionKey: s.env.PGVAULT_ENCRYPTION_KEY})
	if err != nil {
		return false, err
	}
	if data.Secret == "" {
		return false, nil
	}
	return totp.Validate(code, data.Secret), nil
}

func (s *Service) EnableTOTP(ctx context.Context, userID uuid.UUID, code string) error {
	valid, err := s.ValidateTOTP(ctx, userID, code)
	if err != nil {
		return err
	}
	if !valid {
		return fmt.Errorf("invalid authenticator code")
	}
	return s.dbgen.AuthServiceEnableTOTP(ctx, userID)
}

func (s *Service) DisableTOTP(ctx context.Context, userID uuid.UUID, code string) error {
	valid, err := s.ValidateTOTP(ctx, userID, code)
	if err != nil {
		return err
	}
	if !valid {
		return fmt.Errorf("invalid authenticator code")
	}
	return s.dbgen.AuthServiceDisableTOTP(ctx, userID)
}
