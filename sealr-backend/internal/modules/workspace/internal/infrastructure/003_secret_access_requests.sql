CREATE TABLE IF NOT EXISTS web_key_requests (
 project_id text NOT NULL,
 user_id text NOT NULL,
 requested_at timestamptz NOT NULL DEFAULT now(),
 resolved_at timestamptz,
 PRIMARY KEY(project_id,user_id)
);
CREATE INDEX IF NOT EXISTS web_key_requests_pending
 ON web_key_requests(project_id,requested_at) WHERE resolved_at IS NULL;
DO $$
BEGIN
 IF EXISTS (SELECT FROM pg_roles WHERE rolname='sealr') THEN
  GRANT SELECT, INSERT, UPDATE, DELETE ON web_key_requests TO sealr;
 END IF;
END $$;
