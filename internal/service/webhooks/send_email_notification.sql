-- name: WebhooksServiceGetSMTPConfig :one
SELECT smtp_host, smtp_port, smtp_username,
  COALESCE(pgp_sym_decrypt(smtp_password, @encryption_key::TEXT), '')::TEXT AS smtp_password,
  smtp_from, smtp_to, smtp_tls_mode
FROM webhooks WHERE id = @webhook_id;
