#!/bin/sh
# Test sealr-cli/install.sh using a fake docker executable.
set -eu

HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
TMP=$(mktemp -d "${TMPDIR:-/tmp}/sealr-install-test.XXXXXX")
trap 'rm -rf "$TMP"' 0 1 2 15

fail() {
  echo "not ok: $1" >&2
  exit 1
}

mkdir -p "$TMP/bin" "$TMP/home"

cat > "$TMP/bin/docker" <<'EOF'
#!/bin/sh
if [ "$1" = "image" ] && [ "$2" = "inspect" ]; then
  if [ "${FAKE_IMAGE_PRESENT:-1}" = "1" ]; then exit 0; fi
  exit 1
fi
if [ "$1" = "run" ]; then
  printf '%s\n' "$@" > "$FAKE_DOCKER_LOG"
  exit 0
fi
exit 0
EOF
chmod +x "$TMP/bin/docker"

export PATH="$TMP/bin:$PATH"
export FAKE_DOCKER_LOG="$TMP/docker.log"
export SEALR_INSTALL_DIR="$TMP/install"
export SEALR_URL=https://sealr.example.com
export SEALR_HOST_HOME="$TMP/home"

# Missing URL: fail and do not install.
rm -rf "$TMP/install"
mkdir -p "$TMP/install"
if SEALR_URL= sh "$HERE/install.sh" >"$TMP/out" 2>&1; then
  fail "installer accepted an empty SEALR_URL"
fi
grep -q "SEALR_URL is required" "$TMP/out" || fail "missing-URL error message"
[ ! -e "$TMP/install/sealr" ] || fail "installer wrote a wrapper without SEALR_URL"

# Missing image: fail and do not install.
rm -rf "$TMP/install"
mkdir -p "$TMP/install"
if FAKE_IMAGE_PRESENT=0 sh "$HERE/install.sh" >"$TMP/out" 2>&1; then
  fail "installer accepted a missing image"
fi
grep -q "not found" "$TMP/out" || fail "missing-image error message"
[ ! -e "$TMP/install/sealr" ] || fail "installer wrote a wrapper without the image"

# Successful install.
export PATH="$TMP/bin:$TMP/install:$PATH"
sh "$HERE/install.sh" >"$TMP/out"
[ -x "$TMP/install/sealr" ] || fail "installed wrapper is not executable"
grep -q "Installed $TMP/install/sealr" "$TMP/out" || fail "installer did not report success"

# Wrapper passes the expected environment, mounts, image, and command.
cd "$TMP"
WORK=$PWD
if [ "$(id -u)" -eq 0 ]; then
  echo "ok - install.sh (skipped wrapper execution as root)"
  exit 0
fi
: > "$TMP/docker.log"
(
  unset SEALR_URL
  FAKE_DOCKER_LOG="$TMP/docker.log" "$TMP/install/sealr" create payments >/dev/null
)
[ -s "$TMP/docker.log" ] || fail "wrapper did not invoke docker"
grep -Fqx -- "SEALR_URL=https://sealr.example.com" "$TMP/docker.log" || fail "wrapper did not pass the installed SEALR_URL"
grep -Fqx -- "SEALR_HOME=/keys" "$TMP/docker.log" || fail "wrapper did not pass SEALR_HOME"
grep -Fqx -- "$TMP/home:/keys" "$TMP/docker.log" || fail "wrapper did not mount the identity home"
grep -Fqx -- "$WORK:/work" "$TMP/docker.log" || fail "wrapper did not mount the working directory"
grep -Fqx -- "/work" "$TMP/docker.log" || fail "wrapper did not set /work"
grep -Fqx -- "sealr-cli:dev" "$TMP/docker.log" || fail "wrapper did not pass the image"
grep -Fqx -- "create" "$TMP/docker.log" || fail "wrapper did not pass the command"
grep -Fqx -- "payments" "$TMP/docker.log" || fail "wrapper did not pass the argument"

# Dev stack: API container network overrides the installed URL.
: > "$TMP/docker.log"
(
  unset SEALR_URL
  SEALR_API_CONTAINER=api-test FAKE_DOCKER_LOG="$TMP/docker.log" "$TMP/install/sealr" keys development >/dev/null
)
grep -Fqx -- "--network" "$TMP/docker.log" || fail "dev mode did not pass --network"
grep -Fqx -- "container:api-test" "$TMP/docker.log" || fail "dev mode did not use the API container"
grep -Fqx -- "SEALR_URL=http://localhost:8080" "$TMP/docker.log" || fail "dev mode did not use loopback HTTP"

# Reinstall is idempotent.
sh "$HERE/install.sh" >/dev/null
[ -x "$TMP/install/sealr" ] || fail "reinstall removed the wrapper"

echo "ok - install.sh"