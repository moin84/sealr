#!/bin/sh
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
name="sealr-opaque-pg-$$"
out="$root/test-output"
mkdir -p "$out"
dsnfile="$out/opaque-test.dsn"
cleanup() {
  docker rm -f "$name" >/dev/null 2>&1 || true
  rm -f "$dsnfile"
}
trap cleanup EXIT HUP INT TERM

docker run -d --name "$name" -e POSTGRES_PASSWORD=synthetic-test-password \
  -e POSTGRES_DB=sealr -p 127.0.0.1::5432 postgres:17-alpine >/dev/null
port=$(docker port "$name" 5432/tcp | sed 's/.*://')
ready=0
for attempt in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25 26 27 28 29 30; do
  if docker exec "$name" pg_isready -U postgres -d sealr >/dev/null 2>&1; then
    ready=1
    break
  fi
  sleep 1
done
test "$ready" = 1
printf 'postgres://postgres:synthetic-test-password@127.0.0.1:%s/sealr?sslmode=disable\n' "$port" > "$dsnfile"
chmod 600 "$dsnfile"
cd "$root/sealr-backend"
SEALR_TEST_DSN_FILE="$dsnfile" GOCACHE="${GOCACHE:-/tmp/sealr-gocache}" go test ./app -run '^TestPostgres$' -count=1
