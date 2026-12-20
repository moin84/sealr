CREATE TABLE IF NOT EXISTS principals (
 id text PRIMARY KEY,
 enabled boolean NOT NULL
);
DO $$
BEGIN
 IF EXISTS (SELECT FROM pg_roles WHERE rolname='sealr') THEN
  GRANT SELECT ON principals TO sealr;
 END IF;
END $$;
