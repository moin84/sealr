ALTER TABLE web_invitations ADD COLUMN initial_admin boolean NOT NULL DEFAULT false;
CREATE UNIQUE INDEX web_invitations_initial_admin_project ON web_invitations(project_id) WHERE initial_admin;
