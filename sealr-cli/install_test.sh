#!/bin/sh
# Test sealr-cli/install.sh with a fake docker executable.
set -eu

HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
TMP=$(mktemp -d "${TMPDIR:-/tmp}/sealr-install-test.XXXXXX")
trap 'rm -rf "$TMP"' 0 1 2 15

fail() {
  printf 'not ok: %s\n' "$1" >&2
  exit 1
}

mkdir -p "$TMP/bin" "$TMP/home"

cat > "$TMP/bin/docker" <<'EOF'
#!/bin/sh
printf '%s\n' "$*" >> "$FAKE_DOCKER_LOG"
case "$1" in
  image)
    [ "${FAKE_IMAGE_PRESENT:-1}" = "1" ] && exit 0
    exit 1
    ;;
  pull)
    [ "${FAKE_PULL_FAIL:-0}" = "1" ] && exit 1
    exit 0
    ;;
  run)
    exit 0
    ;;
esac
exit 0
EOF
chmod +x "$TMP/bin/docker"

export PATH="$TMP/bin:$PATH"
export FAKE_DOCKER_LOG="$TMP/docker.log"
export SEALR_INSTALL_DIR="$TMP/install"
export SEALR_HOME="$TMP/home"

if [ "$(id -u)" -eq 0 ]; then
  echo "ok - install.sh (skipped as root)"
  exit 0
fi

# Missing origin: fail and do not install.
rm -rf "$TMP/install"
mkdir -p "$TMP/install"
if SEALR_URL= sh "$HERE/install.sh" >"$TMP/out" 2>&1; then
  fail "installer accepted an empty SEALR_URL"
fi
grep -q "SEALR_URL or --api-container is required" "$TMP/out" || fail "missing-URL error message"
[ ! -e "$TMP/install/sealr" ] || fail "installer wrote a launcher without a URL"

# Invalid URL scheme: fail.
if SEALR_URL=sealr.example.com sh "$HERE/install.sh" >"$TMP/out" 2>&1; then
  fail "installer accepted a URL without a scheme"
fi
grep -q "must start with" "$TMP/out" || fail "invalid-scheme error message"

# Missing image and a failing pull: fail without installing.
rm -rf "$TMP/install"
mkdir -p "$TMP/install"
if FAKE_IMAGE_PRESENT=0 FAKE_PULL_FAIL=1 SEALR_URL=https://sealr.example.com \
  sh "$HERE/install.sh" >"$TMP/out" 2>&1; then
  fail "installer accepted an image pull failure"
fi
grep -q "could not pull" "$TMP/out" || fail "missing-image error message"
[ ! -e "$TMP/install/sealr" ] || fail "installer wrote a launcher after a pull failure"

# Successful install, including pulling a missing image.
rm -rf "$TMP/install"
: > "$TMP/docker.log"
FAKE_IMAGE_PRESENT=0 SEALR_URL=https://sealr.example.com \
  sh "$HERE/install.sh" >"$TMP/out" 2>&1 || fail "installer failed: $(cat "$TMP/out")"
[ -x "$TMP/install/sealr" ] || fail "installed launcher is not executable"
[ -x "$TMP/install/sealr-runtime" ] || fail "installed runtime is not executable"
grep -Fqx "pull ghcr.io/moin84/sealr-cli:latest" "$TMP/docker.log" ||
  fail "installer did not pull the missing image"

# The launcher runs the image with the expected environment and mounts.
cd "$TMP"
WORK=$PWD
: > "$TMP/docker.log"
"$TMP/install/sealr" version >/dev/null
grep -Fqx -- "run --rm -i --user $(id -u):$(id -g) --read-only --cap-drop ALL --security-opt=no-new-privileges -e SEALR_HOME=/keys -e SEALR_URL=https://sealr.example.com -v $SEALR_HOME:/keys -v $WORK:/work -w /work ghcr.io/moin84/sealr-cli:latest version" "$TMP/docker.log" ||
  fail "wrapper did not pass the expected docker run arguments"

# The dev API container overrides the public URL with loopback HTTP.
: > "$TMP/docker.log"
SEALR_API_CONTAINER=api-test "$TMP/install/sealr" keys development >/dev/null
grep -Fqx -- "run --rm -i --network container:api-test --user $(id -u):$(id -g) --read-only --cap-drop ALL --security-opt=no-new-privileges -e SEALR_HOME=/keys -e SEALR_URL=http://localhost:8080 -v $SEALR_HOME:/keys -v $WORK:/work -w /work ghcr.io/moin84/sealr-cli:latest keys development" "$TMP/docker.log" ||
  fail "dev container mode did not use the API container network"

# --install-dir and --image are honored.
rm -rf "$TMP/install2" "$TMP/docker.log"
SEALR_URL=https://other.example.com sh "$HERE/install.sh" \
  --image example.com/sealr-cli:9.9.9 --install-dir "$TMP/install2" >/dev/null
[ -x "$TMP/install2/sealr" ] || fail "installer ignored --install-dir"
: > "$TMP/docker.log"
"$TMP/install2/sealr" version >/dev/null
grep -Fq "example.com/sealr-cli:9.9.9 version" "$TMP/docker.log" ||
  fail "installer ignored --image"
grep -Fq "SEALR_URL=https://other.example.com" "$TMP/docker.log" ||
  fail "installer ignored the installed URL"

# API-only install (dev container, no public URL).
rm -rf "$TMP/install3" "$TMP/docker.log"
SEALR_API_CONTAINER=api-test sh "$HERE/install.sh" --install-dir "$TMP/install3" >/dev/null ||
  fail "API-only install failed"
: > "$TMP/docker.log"
"$TMP/install3/sealr" version >/dev/null
grep -Fq -- "--network container:api-test" "$TMP/docker.log" ||
  fail "API-only install did not use the API container network"
grep -Fq -- "-e SEALR_URL=http://localhost:8080" "$TMP/docker.log" ||
  fail "API-only install did not use loopback HTTP"

# Reinstall is idempotent.
SEALR_URL=https://sealr.example.com sh "$HERE/install.sh" >/dev/null
[ -x "$TMP/install/sealr" ] || fail "reinstall removed the launcher"

# Help works without an origin.
sh "$HERE/install.sh" --help >/dev/null || fail "installer --help failed"

echo "ok - install.sh"