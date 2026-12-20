#!/bin/sh
# Requires the sealrcheck stack from tests/e2e.sh on a local Docker engine.
set -eu
cd "$(dirname "$0")/.."
work=$(mktemp -d "$PWD/.sealr-dbtest.XXXXXX")
trap 'rm -rf "$work"' EXIT
(
  cd sealr-backend
  CGO_ENABLED=0 GOOS=linux go test -c -o "$work/dbtest" ./app
)
docker run --rm --read-only --network sealrcheck_storage \
 -v "$work/dbtest:/dbtest:ro" -v "$PWD/deployment/credentials/admin.dsn:/dsn:ro" \
 -e SEALR_TEST_DSN_FILE=/dsn --entrypoint /dbtest sealr-backend:dev -test.v -test.timeout 30s
