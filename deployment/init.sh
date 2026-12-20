#!/bin/sh
set -eu
psql -v ON_ERROR_STOP=1 --username postgres --dbname sealr <<'SQL'
\set pw `cat /run/secrets/runtime`
CREATE ROLE sealr LOGIN PASSWORD :'pw';
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
SQL
