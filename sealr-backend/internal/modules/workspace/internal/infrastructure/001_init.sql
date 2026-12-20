CREATE TABLE IF NOT EXISTS web_projects (
 id text PRIMARY KEY,
 name text NOT NULL,
 slug text NOT NULL UNIQUE,
 created_by text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS web_members (
 project_id text NOT NULL,
 user_id text NOT NULL,
 role text NOT NULL CHECK (role IN ('admin','editor','viewer')),
 created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(project_id,user_id)
);
CREATE INDEX IF NOT EXISTS web_members_user ON web_members(user_id);
CREATE TABLE IF NOT EXISTS web_invitations (
 id text PRIMARY KEY,
 project_id text NOT NULL,
 email text NOT NULL,
 role text NOT NULL CHECK (role IN ('admin','editor','viewer')),
 code text NOT NULL UNIQUE,
 invited_by text NOT NULL,
 accepted_at timestamptz,
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS web_invitations_project ON web_invitations(project_id);
DO $$
BEGIN
 IF EXISTS (SELECT FROM pg_roles WHERE rolname='sealr') THEN
  GRANT SELECT, INSERT, UPDATE, DELETE ON web_projects, web_members, web_invitations TO sealr;
 END IF;
END $$;
