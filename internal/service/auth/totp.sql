-- name: AuthServiceSetTOTPSecret :exec
UPDATE users SET
  totp_secret = pgp_sym_encrypt(@secret::TEXT, @encryption_key::TEXT),
  totp_enabled = FALSE
WHERE id = @user_id;

-- name: AuthServiceGetTOTPData :one
SELECT
  totp_enabled,
  CASE WHEN totp_secret IS NOT NULL
    THEN pgp_sym_decrypt(totp_secret, @encryption_key::TEXT)
    ELSE ''::TEXT
  END AS secret
FROM users WHERE id = @user_id;

-- name: AuthServiceEnableTOTP :exec
UPDATE users SET totp_enabled = TRUE WHERE id = @user_id AND totp_secret IS NOT NULL;

-- name: AuthServiceDisableTOTP :exec
UPDATE users SET totp_enabled = FALSE, totp_secret = NULL WHERE id = @user_id;
