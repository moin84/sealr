#!/bin/sh
# Install the Sealr CLI wrapper. Requires Docker and the published CLI image.
#
# Usage:
#   SEALR_URL=https://sealr.example.com sh install.sh
#   SEALR_URL=https://sealr.example.com SEALR_CLI_IMAGE=ghcr.io/org/sealr-cli:1.0.0 sh install.sh
#   sh install.sh --url https://sealr.example.com --install-dir /usr/local/bin
#
# Environment:
#   SEALR_URL             HTTPS origin of the Sealr API (or use --url)
#   SEALR_CLI_IMAGE       CLI image (default: ghcr.io/moin84/sealr-cli:latest)
#   SEALR_INSTALL_DIR     Install directory (default: ~/.local/bin)
#   SEALR_API_CONTAINER   Docker API container for the Caddy-free dev stack
#
# The installer pulls the image if it is missing and writes a launcher plus a
# runtime wrapper into the install directory. The runtime keeps keys in
# ~/.sealr (mounted at /keys) and the working directory at /work.
set -eu

DEFAULT_IMAGE="ghcr.io/moin84/sealr-cli:latest"

usage() {
  cat <<'EOF'
Usage: SEALR_URL=https://sealr.example.com [options] sh install.sh
       sh install.sh --url https://sealr.example.com [options]

Options:
  --url URL            HTTPS origin of the Sealr API
  --image IMAGE        CLI image (default: ghcr.io/moin84/sealr-cli:latest)
  --install-dir DIR    Directory for the sealr launcher (default: ~/.local/bin)
  --api-container ID   Docker API container for the Caddy-free development stack
  -h, --help           Show this help

Environment variables: SEALR_URL, SEALR_CLI_IMAGE, SEALR_INSTALL_DIR,
SEALR_API_CONTAINER. Run as your normal user, not root.
EOF
}

die() {
  printf 'install: %s\n' "$1" >&2
  exit 1
}

URL="${SEALR_URL:-}"
IMAGE="${SEALR_CLI_IMAGE:-$DEFAULT_IMAGE}"
INSTALL_DIR="${SEALR_INSTALL_DIR:-$HOME/.local/bin}"
API_CONTAINER="${SEALR_API_CONTAINER:-}"

while [ "$#" -gt 0 ]; do
  case "$1" in
    --url)
      [ "$#" -ge 2 ] || die "--url requires a value"
      URL="$2"
      shift 2
      ;;
    --image)
      [ "$#" -ge 2 ] || die "--image requires a value"
      IMAGE="$2"
      shift 2
      ;;
    --install-dir)
      [ "$#" -ge 2 ] || die "--install-dir requires a value"
      INSTALL_DIR="$2"
      shift 2
      ;;
    --api-container)
      [ "$#" -ge 2 ] || die "--api-container requires a value"
      API_CONTAINER="$2"
      shift 2
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    -*)
      die "unknown option: $1 (try --help)"
      ;;
    *)
      URL="$1"
      shift
      ;;
  esac
done

if [ -z "$URL" ] && [ -z "$API_CONTAINER" ]; then
  die "SEALR_URL or --api-container is required (the Sealr HTTPS origin)"
fi
if [ -n "$URL" ]; then
  case "$URL" in
    https://*|http://*) ;;
    *) die "SEALR_URL must start with https:// or http://" ;;
  esac
fi
case "$IMAGE" in
  *" "* | *"'"* | *'"'* | *'\'* | *'
'*)
    die "invalid image name: $IMAGE"
    ;;
esac
case "$INSTALL_DIR" in
  *"'"* | *'"'* | *'\'* | *'
'*)
    die "invalid install directory: $INSTALL_DIR"
    ;;
esac

if [ "$(id -u)" -eq 0 ]; then
  die "run as your normal user, not root"
fi
command -v docker >/dev/null 2>&1 || die "docker is not installed or not in PATH"

if ! docker image inspect "$IMAGE" >/dev/null 2>&1; then
  printf 'Installing: pulling %s\n' "$IMAGE"
  docker pull "$IMAGE" || die "could not pull $IMAGE (set SEALR_CLI_IMAGE to a local image)"
fi

mkdir -p "$INSTALL_DIR" || die "cannot create $INSTALL_DIR"
TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/sealr-install.XXXXXX")"
trap 'rm -rf "$TMP_DIR"' EXIT HUP INT TERM

shquote() {
  printf "'%s'" "$(printf '%s' "$1" | sed "s/'/'\\\\''/g")"
}

{
  printf '#!/bin/sh\nset -eu\n'
  printf 'if [ -z "${SEALR_URL:-}" ]; then SEALR_URL=%s; fi\n' "$(shquote "$URL")"
  printf 'if [ -z "${SEALR_CLI_IMAGE:-}" ]; then SEALR_CLI_IMAGE=%s; fi\n' "$(shquote "$IMAGE")"
  printf 'if [ -z "${SEALR_API_CONTAINER:-}" ]; then SEALR_API_CONTAINER=%s; fi\n' "$(shquote "$API_CONTAINER")"
  printf 'export SEALR_URL SEALR_CLI_IMAGE SEALR_API_CONTAINER\n'
  printf 'exec "$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/sealr-runtime" "$@"\n'
} > "$TMP_DIR/sealr"

cat > "$TMP_DIR/sealr-runtime" <<'EOF'
#!/bin/sh
set -eu

keys="${SEALR_HOME:-$HOME/.sealr}"
mkdir -p -m 700 "$keys"

if [ -n "${SEALR_API_CONTAINER:-}" ]; then
  network="--network container:$SEALR_API_CONTAINER"
  url="http://localhost:8080"
elif [ -n "${SEALR_URL:-}" ]; then
  network=""
  url="$SEALR_URL"
else
  echo "sealr: SEALR_URL (HTTPS origin) or SEALR_API_CONTAINER is required" >&2
  exit 1
fi

if [ -t 0 ]; then
  attach="-it"
else
  attach="-i"
fi

# shellcheck disable=SC2086
exec docker run --rm $attach $network \
  --user "$(id -u):$(id -g)" \
  --read-only \
  --cap-drop ALL \
  --security-opt=no-new-privileges \
  -e SEALR_HOME=/keys \
  -e SEALR_URL="$url" \
  -v "$keys:/keys" \
  -v "$PWD:/work" \
  -w /work \
  "$SEALR_CLI_IMAGE" "$@"
EOF

chmod 755 "$TMP_DIR/sealr" "$TMP_DIR/sealr-runtime"
mv -f "$TMP_DIR/sealr" "$INSTALL_DIR/sealr"
mv -f "$TMP_DIR/sealr-runtime" "$INSTALL_DIR/sealr-runtime"

# Smoke-test the launcher without touching the network.
if ! "$INSTALL_DIR/sealr" version >/dev/null 2>&1; then
  die "installed sealr but its smoke test failed; check the Docker image and registry"
fi

printf 'Installed %s\n' "$INSTALL_DIR/sealr"
printf 'Image:  %s\n' "$IMAGE"
if [ -n "$URL" ]; then
  printf 'API:    %s\n' "$URL"
else
  printf 'API:    container %s (loopback HTTP)\n' "$API_CONTAINER"
fi
case ":$PATH:" in
  *":$INSTALL_DIR:"*) ;;
  *) printf 'Note: add %s to PATH to run sealr directly.\n' "$INSTALL_DIR" >&2 ;;
esac
printf 'Next: sealr init\n'