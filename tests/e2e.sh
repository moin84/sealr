#!/bin/sh
# Run only against a dedicated, disposable Compose project.
set -eu
export SEALR_BIND=127.0.0.1:18443 DOMAIN=localhost SEALR_MASTER_KEY=synthetic-master-key
cd "$(dirname "$0")/.."
dc() { docker compose -p sealrcheck -f deployment/compose.prod.yaml -f deployment/compose.prod.build.yaml "$@"; }
dc build api frontend migrate
export SEALR_OPAQUE_SERVER_SETUP="$(docker run --rm sealr-backend:dev opaque-setup)"
dc up -d --force-recreate
dc run --rm --no-deps migrate migrate
work=$(mktemp -d "$PWD/.sealr-e2e.XXXXXX")
trap 'rm -rf "$work"' EXIT
mkdir -m 700 "$work/alice" "$work/bob"
openssl rand -hex 32 > "$work/pass"
chmod 600 "$work/pass"
dc cp caddy:/data/caddy/pki/authorities/local/root.crt "$work/root.crt"
cid=$(dc ps -q caddy)
test "$(docker image inspect sealr-cli:dev --format '{{.Config.User}}')" = '65532:65532'
test "$(curl -fsS --cacert "$work/root.crt" https://localhost:18443/ready -o /dev/null -w '%{http_code}')" = 200
curl -fsS --cacert "$work/root.crt" -c "$work/web.jar" https://localhost:18443/ -o "$work/setup.html"
test -n "$(dc ps -q frontend)"
test "$(dc ps -q frontend)" != "$(dc ps -q api)"
curl -fsS --cacert "$work/root.crt" https://localhost:18443/assets/app.css | grep -q -- '--ink:'
grep -q 'Create the super admin' "$work/setup.html"
./tests/browser-secrets.sh "$(dc ps -q frontend)" prod@example.test synthetic-master-key 'Prod Admin'
client() {
 who=$1
 shift
 docker run --rm -i --network "container:$cid" --user "$(id -u):$(id -g)" \
  -v "$work/$who:/keys" -v "$work/pass:/pass:ro" -v "$work/root.crt:/ca:ro" \
  -e SSL_CERT_FILE=/ca -e SEALR_PASSPHRASE_FILE=/pass -e SEALR_YES=1 -e SEALR_URL=https://localhost sealr-cli:dev "$@"
}
admin() { dc run --rm --no-deps migrate "$@"; }
deny() { if "$@" > "$work/result" 2>&1; then echo "unexpected success";exit 1;fi;grep -q 'access denied' "$work/result"; }
alice=$(client alice init)
bob=$(client bob init)
admin allow "$alice"
admin allow "$bob"
project="p$(openssl rand -hex 6)"
client alice create "$project"
printf 'SYNTHETIC_NAME=synthetic-secret-91\n' > "$work/alice/a"
client alice push "$project" development /keys/a
client alice grant "$project" "$bob" viewer
client bob trust "$project" "$(cat "$work/alice/$project.head")"
client bob pull "$project" development /keys/b
cmp "$work/alice/a" "$work/bob/b"
printf 'OTHER=42\n' >> "$work/bob/b"
deny client bob push "$project" development /keys/b
client alice grant "$project" "$bob" editor
client bob push "$project" development /keys/b
revision=$(cat "$work/bob/$project.head")
printf 'THIRD=3\n' >> "$work/bob/b"
client bob push "$project" development /keys/b
client alice rollback "$project" development "$revision"
client alice pull "$project" development /keys/after
printf 'THIRD=3\n' >> "$work/alice/a"
cmp "$work/alice/a" "$work/alice/after"
test "$(client alice get "$project" development SYNTHETIC_NAME)" = synthetic-secret-91
client alice keys "$project" development | grep -qx SYNTHETIC_NAME
client alice set "$project" development EXTRA_KEY extra-value
test "$(client alice get "$project" development EXTRA_KEY)" = extra-value
client alice unset "$project" development EXTRA_KEY
if client alice keys "$project" development | grep -qx EXTRA_KEY; then echo "key not removed"; exit 1; fi
client alice verify "$project" | grep -q '^verified '
client alice dashboard "$project" /keys/report.html
grep -q "$bob" "$work/alice/report.html"
client alice remove "$project" "$bob"
client alice dashboard "$project" /keys/report-after-remove.html
grep -q 'Removed member' "$work/alice/report-after-remove.html"
deny client bob history "$project" development
admin disable "$bob"
admin disable "$alice"
deny client alice history "$project" development
dc exec -T db pg_dump -U postgres sealr > "$work/dump"
dc exec -T db psql -U postgres -d sealr -At -c "SELECT convert_from(body, 'UTF8') FROM events" > "$work/events"
dc exec -T db psql -U postgres -d sealr -At -c "SELECT count(*) FROM audit_log WHERE status=200" | grep -qE '^[1-9][0-9]*$'
dc logs api frontend caddy > "$work/logs"
if grep -Eq 'synthetic-secret-91|SYNTHETIC_NAME' "$work/dump" "$work/events" "$work/logs" "$work/alice/report.html";then exit 1;fi
dc stop db
status=$(curl -sS --cacert "$work/root.crt" https://localhost:18443/ready -o /dev/null -w '%{http_code}')
dc start db
test "$status" = 503
echo "Sealr end-to-end checks passed"
