#!/bin/sh
# Test deployment/publish.sh with a fake docker buildx.
set -eu

HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
TMP=$(mktemp -d "${TMPDIR:-/tmp}/sealr-publish-test.XXXXXX")
trap 'rm -rf "$TMP"' 0 1 2 15

fail() {
  printf 'not ok: %s\n' "$1" >&2
  exit 1
}

cat > "$TMP/docker" <<'EOF'
#!/bin/sh
printf '%s\n' "$*" >> "$FAKE_DOCKER_LOG"
case "$1 $2" in
  "buildx version" | "buildx build") exit 0 ;;
esac
exit 0
EOF
chmod +x "$TMP/docker"
mkdir -p "$TMP/bin"
cp "$TMP/docker" "$TMP/bin/docker"
export PATH="$TMP/bin:$PATH"
export FAKE_DOCKER_LOG="$TMP/docker.log"

run_publish() {
  : > "$FAKE_DOCKER_LOG"
  SEALR_REGISTRY=registry.example.com/team \
    SEALR_VERSION=1.2.3 \
    SEALR_PUSH_LATEST="${PUSH_LATEST:-1}" \
    SEALR_BUILD_ATTESTATIONS="${ATTESTATIONS:-1}" \
    SEALR_PLATFORMS="${PLATFORMS:-}" \
    sh "$HERE/publish.sh" >"$TMP/out" 2>&1
}

if SEALR_REGISTRY= sh "$HERE/publish.sh" >"$TMP/out" 2>&1; then
  fail "publish accepted an empty registry"
fi
grep -q "SEALR_REGISTRY is required" "$TMP/out" || fail "missing-registry error message"

if SEALR_REGISTRY=registry.example.com SEALR_VERSION=1.0.0-dev \
  sh "$HERE/publish.sh" >"$TMP/out" 2>&1; then
  fail "publish accepted a development version"
fi
grep -q "refusing to publish a development version" "$TMP/out" ||
  fail "dev-version error message"

if PUSH_LATEST=0 ATTESTATIONS=0 PLATFORMS=linux/amd64 run_publish; then
  :
else
  fail "publish failed for a minimal tag set"
fi
grep -Fq -- "--tag registry.example.com/team/sealr-backend:1.2.3 " "$FAKE_DOCKER_LOG" ||
  fail "backend version tag missing"
grep -Fq -- "--tag registry.example.com/team/sealr-frontend:1.2.3 " "$FAKE_DOCKER_LOG" ||
  fail "frontend version tag missing"
grep -Fq -- "--tag registry.example.com/team/sealr-cli:1.2.3 " "$FAKE_DOCKER_LOG" ||
  fail "CLI version tag missing"
if grep -q ":latest" "$FAKE_DOCKER_LOG"; then
  fail "published latest when PUSH_LATEST=0"
fi
if grep -q -- "--provenance=true" "$FAKE_DOCKER_LOG"; then
  fail "published attestations when disabled"
fi
grep -Fq -- "--platform linux/amd64" "$FAKE_DOCKER_LOG" ||
  fail "platform not forwarded"
test "$(grep -c 'buildx build' "$FAKE_DOCKER_LOG")" -eq 3 ||
  fail "expected three image builds"

if ! PUSH_LATEST=1 ATTESTATIONS=1 run_publish; then
  fail "publish failed with default tags"
fi
grep -q ":latest" "$FAKE_DOCKER_LOG" || fail "latest tag not published by default"
grep -q -- "--provenance=true --sbom=true" "$FAKE_DOCKER_LOG" ||
  fail "attestations not enabled by default"

# Automatic login uses the token on stdin and never in docker arguments.
: > "$FAKE_DOCKER_LOG"
if SEALR_REGISTRY=registry.example.com/team SEALR_VERSION=1.2.3 SEALR_PUSH_LATEST=0 \
  SEALR_BUILD_ATTESTATIONS=0 GHCR_TOKEN=synthetic-token GHCR_USER=testuser \
  sh "$HERE/publish.sh" >"$TMP/out" 2>&1; then
  :
else
  fail "auto-login publish failed"
fi
grep -Fq -- "login registry.example.com -u testuser --password-stdin" "$FAKE_DOCKER_LOG" ||
  fail "automatic docker login not used"
if grep -q "synthetic-token" "$FAKE_DOCKER_LOG"; then
  fail "token leaked into docker arguments"
fi

# A token without a username fails clearly.
if env -u GHCR_USER -u REGISTRY_USERNAME -u GITHUB_ACTOR GHCR_TOKEN=synthetic-token \
  SEALR_REGISTRY=registry.example.com SEALR_VERSION=1.2.3 \
  sh "$HERE/publish.sh" >"$TMP/out" 2>&1; then
  fail "publish accepted a token without a username"
fi
grep -q "GHCR_USER" "$TMP/out" || fail "missing-username error message"

# Without a token, no login is attempted.
: > "$FAKE_DOCKER_LOG"
if env -u GHCR_TOKEN -u REGISTRY_TOKEN -u GHCR_USER -u REGISTRY_USERNAME -u GITHUB_ACTOR \
  SEALR_REGISTRY=registry.example.com/team SEALR_VERSION=1.2.3 SEALR_PUSH_LATEST=0 \
  SEALR_BUILD_ATTESTATIONS=0 sh "$HERE/publish.sh" >"$TMP/out" 2>&1; then
  :
else
  fail "publish failed without a token"
fi
if grep -q " login " "$FAKE_DOCKER_LOG"; then
  fail "unexpected login without a token"
fi

if ! grep -q "sh sealr-cli/install.sh" "$TMP/out"; then
  fail "publish output does not print CLI install instructions"
fi
grep -q "SEALR_BACKEND_IMAGE=registry.example.com/team/sealr-backend:1.2.3" "$TMP/out" ||
  fail "publish output does not print the deployed backend image reference"
grep -q "SEALR_FRONTEND_IMAGE=registry.example.com/team/sealr-frontend:1.2.3" "$TMP/out" ||
  fail "publish output does not print the deployed frontend image reference"

echo "ok - publish.sh"