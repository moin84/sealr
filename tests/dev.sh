#!/bin/sh
# Development stack check: loopback HTTP frontend, no Caddy.
# Run only against a dedicated, disposable Compose project.
set -eu
export SEALR_MASTER_KEY=sealr-dev-master-key SEALR_DEV_BIND=127.0.0.1:18080
cd "$(dirname "$0")/.."
dc() { docker compose -p sealrdevcheck -f deployment/compose.dev.yaml "$@"; }
if dc config --services | grep -qx caddy; then
  echo "development stack must not include caddy"
  exit 1
fi
dc build api frontend
export SEALR_OPAQUE_SERVER_SETUP="$(docker run --rm sealr-backend:dev opaque-setup)"
dc up -d --force-recreate frontend
curl --retry 10 --retry-connrefused --retry-delay 1 -fsS http://127.0.0.1:18080/assets/app.css -o /dev/null
dc up -d --force-recreate api
work=$(mktemp -d "$PWD/.sealr-dev-e2e.XXXXXX")
trap 'rm -rf "$work"' EXIT
mkdir -m 700 "$work/alice"
openssl rand -hex 32 > "$work/pass"
chmod 600 "$work/pass"
test "$(curl --retry 10 --retry-delay 1 -fsS http://127.0.0.1:18080/ready -o /dev/null -w '%{http_code}')" = 200
dc exec -T db psql -U postgres -d sealr -q -c "DELETE FROM web_sessions; DELETE FROM web_invitations; DELETE FROM web_members; DELETE FROM web_projects; DELETE FROM web_users;" >/dev/null
curl -fsS -c "$work/web.jar" http://127.0.0.1:18080/ -o "$work/setup.html"
test -n "$(dc ps -q frontend)"
test "$(dc ps -q frontend)" != "$(dc ps -q api)"
curl -fsS http://127.0.0.1:18080/assets/app.css | grep -q -- '--ink:'
curl -fsS http://127.0.0.1:18080/assets/app.css | grep -Fq '.action-menu-panel[hidden] { display: none; }'
curl -fsS http://127.0.0.1:18080/assets/app.js | grep -Fq 'aria-expanded'
grep -q 'Create the super admin' "$work/setup.html"
aid=$(dc ps -q frontend)
test -n "$aid"
./tests/browser-secrets.sh "$aid" browser-secrets@example.test sealr-dev-master-key 'Browser Smoke Admin'
client() {
 docker run --rm -i --network "container:$aid" --user "$(id -u):$(id -g)" \
  -v "$work/alice:/keys" -v "$work/pass:/pass:ro" \
  -e SEALR_PASSPHRASE_FILE=/pass -e SEALR_YES=1 -e SEALR_URL=http://localhost:8080 sealr-cli:dev "$@"
}
alice=$(client init)
dc run --rm --no-deps migrate allow "$alice"
project="p$(openssl rand -hex 6)"
client create "$project"
printf 'SYNTHETIC_NAME=dev-secret-17\n' > "$work/alice/a"
client push "$project" development /keys/a
test "$(client get "$project" development SYNTHETIC_NAME)" = dev-secret-17
client verify "$project" | grep -q '^verified '
dc exec -T db psql -U postgres -d sealr -At -c "SELECT count(*) FROM audit_log WHERE status=200" | grep -qE '^[1-9][0-9]*$'
dc down -v
echo "Sealr development stack checks passed"
