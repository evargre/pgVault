-- +goose Up
ALTER TABLE webhooks ADD COLUMN channel TEXT NOT NULL DEFAULT 'webhook' CHECK (channel IN ('webhook', 'email'));
ALTER TABLE webhooks ALTER COLUMN url DROP NOT NULL;
ALTER TABLE webhooks ALTER COLUMN method DROP NOT NULL;
ALTER TABLE webhooks ADD COLUMN smtp_host TEXT;
ALTER TABLE webhooks ADD COLUMN smtp_port INTEGER;
ALTER TABLE webhooks ADD COLUMN smtp_username TEXT;
ALTER TABLE webhooks ADD COLUMN smtp_password BYTEA;
ALTER TABLE webhooks ADD COLUMN smtp_from TEXT;
ALTER TABLE webhooks ADD COLUMN smtp_to TEXT;
ALTER TABLE webhooks ADD COLUMN smtp_tls_mode TEXT DEFAULT 'starttls' CHECK (smtp_tls_mode IN ('starttls', 'tls', 'none'));
-- +goose Down
ALTER TABLE webhooks DROP COLUMN smtp_tls_mode, DROP COLUMN smtp_to, DROP COLUMN smtp_from, DROP COLUMN smtp_password, DROP COLUMN smtp_username, DROP COLUMN smtp_port, DROP COLUMN smtp_host, DROP COLUMN channel;
ALTER TABLE webhooks ALTER COLUMN method SET NOT NULL;
ALTER TABLE webhooks ALTER COLUMN url SET NOT NULL;
