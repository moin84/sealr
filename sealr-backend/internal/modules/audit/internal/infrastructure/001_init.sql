CREATE TABLE IF NOT EXISTS audit_log (
 id bigserial PRIMARY KEY,
 actor text NOT NULL,
 project text NOT NULL,
 write boolean NOT NULL,
 status integer NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS audit_log_created_at ON audit_log(created_at);
CREATE OR REPLACE FUNCTION sealr_audit_no_update() RETURNS trigger AS $$
BEGIN
 RAISE EXCEPTION 'audit_log is append-only';
END;
$$ LANGUAGE plpgsql;
DROP TRIGGER IF EXISTS audit_log_no_update ON audit_log;
CREATE TRIGGER audit_log_no_update BEFORE UPDATE ON audit_log
 FOR EACH ROW EXECUTE FUNCTION sealr_audit_no_update();
DO $$
BEGIN
 IF EXISTS (SELECT FROM pg_roles WHERE rolname='sealr') THEN
  GRANT SELECT, INSERT, DELETE ON audit_log TO sealr;
  GRANT USAGE, SELECT ON SEQUENCE audit_log_id_seq TO sealr;
 END IF;
END $$;
