#!/bin/sh
# Publish production Sealr images to a registry.
#
# Environment:
#   SEALR_REGISTRY        Registry host/owner, e.g. ghcr.io/moin84 (required)
#   SEALR_VERSION         Release version, e.g. 1.4.0 (defaults to the latest git tag)
#   SEALR_IMAGE_PREFIX    Prefix for the three images (default: $SEALR_REGISTRY/sealr)
#   SEALR_PLATFORMS       Comma-separated platforms, e.g. linux/amd64,linux/arm64
#   SEALR_PUSH_LATEST     Set 0 to skip the mutable latest tag (default: 1)
#   SEALR_BUILD_ATTESTATIONS Set 0 to omit provenance/SBOM attestations (default: 1)
#   SEALR_ALLOW_DEV       Set 1 to allow a -dev version (normally rejected)
#   GHCR_TOKEN            Token for automatic docker login (optional)
#   GHCR_USER             GitHub username for login (optional; falls back to GITHUB_ACTOR)
#   SEALR_LOGIN           Set 0 to skip automatic login (default: 1)
#
# Only production images are built and pushed. Build the CLI image from the
# repository root because it embeds the backend public protocol.
set -eu

cd "$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"

usage() {
  cat <<'EOF'
Usage: SEALR_REGISTRY=ghcr.io/org [SEALR_VERSION=1.0.0] sh deployment/publish.sh

Builds and pushes the production backend, frontend, and CLI images.
Set GHCR_TOKEN and GHCR_USER to log in automatically, or run docker login first.
EOF
}

die() {
  printf 'publish: %s\n' "$1" >&2
  exit 1
}

case "${1:-}" in
  ""|-h|--help) ;;
  *) die "unknown argument: $1 (try --help)" ;;
esac

command -v docker >/dev/null 2>&1 || die "docker is not installed or not in PATH"
docker buildx version >/dev/null 2>&1 || die "docker buildx is required"

SEALR_REGISTRY="${SEALR_REGISTRY:-}"
[ -n "$SEALR_REGISTRY" ] || die "SEALR_REGISTRY is required, e.g. SEALR_REGISTRY=ghcr.io/moin84"
case "$SEALR_REGISTRY" in
  *" "* | *'"'* | *"'"* | *'\'*) die "SEALR_REGISTRY contains unsupported characters" ;;
esac

SEALR_IMAGE_PREFIX="${SEALR_IMAGE_PREFIX:-$SEALR_REGISTRY/sealr}"
SEALR_PUSH_LATEST="${SEALR_PUSH_LATEST:-1}"
SEALR_BUILD_ATTESTATIONS="${SEALR_BUILD_ATTESTATIONS:-1}"
SEALR_PLATFORMS="${SEALR_PLATFORMS:-}"

if [ -z "${SEALR_VERSION:-}" ]; then
  SEALR_VERSION="$(git describe --tags --abbrev=0 2>/dev/null || true)"
fi
[ -n "${SEALR_VERSION:-}" ] ||
  die "SEALR_VERSION is required (or create a git tag); e.g. SEALR_VERSION=1.0.0"

case "$SEALR_VERSION" in
  *[!A-Za-z0-9_.-]*) die "invalid SEALR_VERSION: $SEALR_VERSION" ;;
esac
if [ "${#SEALR_VERSION}" -gt 128 ]; then
  die "SEALR_VERSION is too long"
fi
case "$SEALR_VERSION" in
  *dev*|*DEV*) [ "${SEALR_ALLOW_DEV:-0}" = 1 ] ||
    die "refusing to publish a development version: $SEALR_VERSION" ;;
esac

backend="$SEALR_IMAGE_PREFIX-backend"
frontend="$SEALR_IMAGE_PREFIX-frontend"
cli="$SEALR_IMAGE_PREFIX-cli"

tags() {
  printf '%s:%s' "$1" "$SEALR_VERSION"
  if [ "$SEALR_PUSH_LATEST" = 1 ]; then
    printf ' %s:latest' "$1"
  fi
}

build() {
  name=$1
  context=$2
  dockerfile=$3
  printf '\n==> Publishing %s\n' "$(tags "$name")"
  flags="--tag $name:$SEALR_VERSION"
  if [ "$SEALR_PUSH_LATEST" = 1 ]; then
    flags="$flags --tag $name:latest"
  fi
  if [ -n "$SEALR_PLATFORMS" ]; then
    flags="$flags --platform $SEALR_PLATFORMS"
  fi
  if [ "$SEALR_BUILD_ATTESTATIONS" != 0 ]; then
    flags="$flags --provenance=true --sbom=true"
  fi
  # Image names, versions, platforms, and attestation flags are validated above.
  # shellcheck disable=SC2086
  docker buildx build --pull --push --file "$dockerfile" $flags "$context"
}

printf 'Registry: %s\nVersion:  %s\n' "$SEALR_REGISTRY" "$SEALR_VERSION"
printf 'Images:   %s, %s, %s\n' "$backend" "$frontend" "$cli"

if [ "${SEALR_LOGIN:-1}" != 0 ]; then
  token="${GHCR_TOKEN:-${REGISTRY_TOKEN:-}}"
  if [ -n "$token" ]; then
    user="${GHCR_USER:-${REGISTRY_USERNAME:-${GITHUB_ACTOR:-}}}"
    [ -n "$user" ] || die "GHCR_USER (or REGISTRY_USERNAME/GITHUB_ACTOR) is required when a token is set"
    host="${SEALR_REGISTRY%%/*}"
    printf 'Logging in to %s...\n' "$host"
    printf '%s\n' "$token" | docker login "$host" -u "$user" --password-stdin ||
      die "docker login to $host failed"
  else
    printf 'No GHCR_TOKEN set; relying on an existing docker login.\n'
  fi
fi

build "$backend" sealr-backend deployment/Dockerfile.backend
build "$frontend" sealr-frontend deployment/Dockerfile.frontend
build "$cli" . deployment/Dockerfile.cli

printf '\nPublished production images.\n'
printf 'Deploy with:\n'
printf '  SEALR_BACKEND_IMAGE=%s SEALR_FRONTEND_IMAGE=%s SEALR_IMAGE_TAG=%s docker compose -f deployment/compose.prod.yaml pull\n' \
  "$backend:$SEALR_VERSION" "$frontend:$SEALR_VERSION" "$SEALR_VERSION"
printf '  SEALR_BACKEND_IMAGE=%s SEALR_FRONTEND_IMAGE=%s SEALR_IMAGE_TAG=%s docker compose -f deployment/compose.prod.yaml up -d\n' \
  "$backend:$SEALR_VERSION" "$frontend:$SEALR_VERSION" "$SEALR_VERSION"
printf 'Install the CLI:\n'
printf '  SEALR_URL=https://YOUR_DOMAIN SEALR_CLI_IMAGE=%s:%s sh sealr-cli/install.sh\n' "$cli" "$SEALR_VERSION"