-- name: WebhooksServiceUpdateWebhook :one
UPDATE webhooks SET
  name = COALESCE(sqlc.narg('name'), name), is_active = COALESCE(sqlc.narg('is_active'), is_active),
  event_type = COALESCE(sqlc.narg('event_type'), event_type), target_ids = @target_ids,
  url = COALESCE(sqlc.narg('url'), url), method = COALESCE(sqlc.narg('method'), method),
  headers = COALESCE(sqlc.narg('headers'), headers), body = COALESCE(sqlc.narg('body'), body),
  channel = COALESCE(sqlc.narg('channel'), channel), smtp_host = COALESCE(sqlc.narg('smtp_host'), smtp_host),
  smtp_port = COALESCE(sqlc.narg('smtp_port'), smtp_port), smtp_username = COALESCE(sqlc.narg('smtp_username'), smtp_username),
  smtp_password = CASE WHEN sqlc.narg('smtp_password')::TEXT IS NULL OR sqlc.narg('smtp_password')::TEXT = '' THEN smtp_password ELSE pgp_sym_encrypt(sqlc.narg('smtp_password')::TEXT, @encryption_key::TEXT) END,
  smtp_from = COALESCE(sqlc.narg('smtp_from'), smtp_from), smtp_to = COALESCE(sqlc.narg('smtp_to'), smtp_to),
  smtp_tls_mode = COALESCE(sqlc.narg('smtp_tls_mode'), smtp_tls_mode)
WHERE id = @webhook_id RETURNING *;
