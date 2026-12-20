CREATE TABLE IF NOT EXISTS events (
 project text NOT NULL,
 seq integer NOT NULL CHECK(seq BETWEEN 1 AND 4096),
 body bytea NOT NULL,
 PRIMARY KEY(project,seq)
);
DO $$
BEGIN
 IF EXISTS (SELECT FROM pg_roles WHERE rolname='sealr') THEN
  GRANT SELECT, INSERT ON events TO sealr;
 END IF;
END $$;
