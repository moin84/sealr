#!/bin/sh
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
out="$root/test-output"
fixture="$out/opaque-browser-interop.json"
mkdir -p "$out"
trap 'rm -f "$fixture"' EXIT HUP INT TERM

docker run --rm -v "$root/sealr-frontend:/workspace" -v "$out:/out" -w /workspace node:24-alpine \
  sh -lc 'npm ci --no-audit --no-fund >/dev/null && node tools/opaque-interop-client.mjs registration-start /out/opaque-browser-interop.json'

run_go_stage() {
  (cd "$root/sealr-backend" && \
    SEALR_OPAQUE_INTEROP_STAGE="$1" \
    SEALR_OPAQUE_INTEROP_FIXTURE="$fixture" \
    GOCACHE="${GOCACHE:-/tmp/sealr-gocache}" \
    go test ./internal/modules/authentication/internal/infrastructure -run '^TestBrowserOPAQUEInteropStages$' -count=1)
}

run_go_stage registration-response
docker run --rm -v "$root/sealr-frontend:/workspace" -v "$out:/out" -w /workspace node:24-alpine \
  node tools/opaque-interop-client.mjs registration-finish /out/opaque-browser-interop.json
run_go_stage login-response
docker run --rm -v "$root/sealr-frontend:/workspace" -v "$out:/out" -w /workspace node:24-alpine \
  node tools/opaque-interop-client.mjs login-finish /out/opaque-browser-interop.json
run_go_stage login-finish
