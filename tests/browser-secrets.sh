#!/bin/sh
set -eu
frontend_id=$1
email=$2
master_key=$3
name=$4
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
docker run --rm --network "container:$frontend_id" \
  -v "$root/sealr-frontend:/workspace" -w /workspace \
  -e SEALR_SMOKE_EMAIL="$email" -e SEALR_SMOKE_MASTER_KEY="$master_key" -e SEALR_SMOKE_NAME="$name" \
  node:24-alpine sh -lc 'npm ci --no-audit --no-fund >/dev/null && node tools/opaque-smoke.mjs http://localhost:8080 "$SEALR_SMOKE_EMAIL" "$SEALR_SMOKE_MASTER_KEY" "$SEALR_SMOKE_NAME"'
