#!/bin/sh
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
out="$root/test-output"
fixture="$out/browser-interop.json"
mkdir -p "$out"
trap 'rm -f "$fixture"' EXIT HUP INT TERM

docker run --rm \
  -v "$root/sealr-frontend:/workspace" \
  -v "$out:/out" \
  -w /workspace \
  node:24-alpine sh -lc 'npm ci --no-audit --no-fund >/dev/null && node tools/generate-interop-fixture.mjs /out/browser-interop.json'

cd "$root/sealr-backend"
SEALR_BROWSER_INTEROP_FIXTURE="$fixture" GOCACHE="${GOCACHE:-/tmp/sealr-gocache}" go test ./protocol/projects -run '^TestBrowserCryptoInterop$' -count=1
