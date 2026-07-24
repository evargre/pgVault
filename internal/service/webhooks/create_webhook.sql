-- name: WebhooksServiceCreateWebhook :one
INSERT INTO webhooks (
  name, is_active, event_type, target_ids, url, method, headers, body, channel,
  smtp_host, smtp_port, smtp_username, smtp_password, smtp_from, smtp_to, smtp_tls_mode
) VALUES (
  @name, @is_active, @event_type, @target_ids, @url, @method, @headers, @body, @channel,
  @smtp_host, @smtp_port, @smtp_username,
  CASE WHEN @smtp_password::TEXT = '' THEN NULL ELSE pgp_sym_encrypt(@smtp_password::TEXT, @encryption_key::TEXT) END,
  @smtp_from, @smtp_to, @smtp_tls_mode
) RETURNING *;
