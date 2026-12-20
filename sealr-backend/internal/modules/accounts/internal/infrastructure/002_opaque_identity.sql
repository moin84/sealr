ALTER TABLE web_users ADD COLUMN IF NOT EXISTS identity_id text UNIQUE;
ALTER TABLE web_users ADD COLUMN IF NOT EXISTS opaque_record bytea;
ALTER TABLE web_users ADD COLUMN IF NOT EXISTS encrypted_identity bytea;
