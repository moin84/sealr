CREATE TABLE IF NOT EXISTS requests (
 nonce text PRIMARY KEY,
 expires bigint NOT NULL
);
CREATE INDEX IF NOT EXISTS requests_expiry ON requests(expires);
DO $$
BEGIN
 IF EXISTS (SELECT FROM pg_roles WHERE rolname='sealr') THEN
  GRANT SELECT, INSERT, DELETE ON requests TO sealr;
 END IF;
END $$;
