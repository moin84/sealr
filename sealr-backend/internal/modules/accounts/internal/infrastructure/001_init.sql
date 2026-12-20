CREATE TABLE IF NOT EXISTS web_users (
 id text PRIMARY KEY,
 name text NOT NULL,
 email text NOT NULL UNIQUE,
 password_hash text NOT NULL,
 role text NOT NULL CHECK (role IN ('super_admin','user')),
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS web_sessions (
 token_hash bytea PRIMARY KEY,
 user_id text NOT NULL,
 csrf_token text NOT NULL,
 expires_at timestamptz NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS web_sessions_user ON web_sessions(user_id);
CREATE INDEX IF NOT EXISTS web_sessions_expiry ON web_sessions(expires_at);
DO $$
BEGIN
 IF EXISTS (SELECT FROM pg_roles WHERE rolname='sealr') THEN
  GRANT SELECT, INSERT, UPDATE, DELETE ON web_users, web_sessions TO sealr;
 END IF;
END $$;
