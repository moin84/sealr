-- One-time transition requested for the OPAQUE/client-identity model.
-- Keep schemas and sealr_migrations; discard all legacy account/workspace/event state.
TRUNCATE TABLE audit_log, requests, events, principals,
  web_sessions, web_invitations, web_members, web_projects, web_users
  RESTART IDENTITY;
