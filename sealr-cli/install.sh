#!/bin/sh
# Install the sealr CLI wrapper. Requires Docker and a local CLI image.
set -eu

INSTALL_DIR="${SEALR_INSTALL_DIR:-$HOME/.local/bin}"
IMAGE="${SEALR_CLI_IMAGE:-sealr-cli:dev}"
URL="${SEALR_URL:-}"

usage() {
  cat >&2 <<'EOF'
Usage: SEALR_URL=https://sealr.example.com [SEALR_CLI_IMAGE=sealr-cli:dev] [SEALR_INSTALL_DIR=$HOME/.local/bin] sh install-cli.sh

Installs a `sealr` wrapper that runs the Sealr CLI Docker image.
The image must already exist locally (docker pull or docker load).
Set SEALR_API_CONTAINER=<api-container> when using the local dev stack.
EOF
}

if [ -z "$URL" ]; then
  echo "error: SEALR_URL is required (the Sealr HTTPS origin)" >&2
  usage
  exit 1
fi

case "$URL" in
  https://*|http://*) ;;
  *)
    echo "error: SEALR_URL must start with https:// or http://" >&2
    exit 1
    ;;
esac

case "$URL$IMAGE" in
  *'"'* | *'$'* | *'`'* | *'\'*)
    echo "error: SEALR_URL and SEALR_CLI_IMAGE must not contain quotes, backticks, dollar signs, or backslashes" >&2
    exit 1
    ;;
esac

if ! command -v docker >/dev/null 2>&1; then
  echo "error: docker is not installed or not in PATH" >&2
  exit 1
fi

if ! docker image inspect "$IMAGE" >/dev/null 2>&1; then
  echo "error: local Docker image '$IMAGE' not found." >&2
  echo "Pull or load it first, for example:" >&2
  echo "  docker pull $IMAGE" >&2
  echo "  docker load -i sealr-cli.tar" >&2
  exit 1
fi

mkdir -p "$INSTALL_DIR"
TMP="$(mktemp "$INSTALL_DIR/.sealr.XXXXXX")"
trap 'rm -f "$TMP"' 0 1 2 15

{
  printf '%s\n' '#!/bin/sh'
  printf '%s\n' 'set -eu'
  printf 'URL="${SEALR_URL:-%s}"\n' "$URL"
  printf 'IMAGE="${SEALR_CLI_IMAGE:-%s}"\n' "$IMAGE"
  printf '%s\n' '
HOST_HOME="${SEALR_HOST_HOME:-$HOME/.sealr}"

if [ "$(id -u)" -eq 0 ]; then
  echo "sealr: run as your normal user, not root" >&2
  exit 1
fi

mkdir -p "$HOST_HOME" || exit 1
chmod 700 "$HOST_HOME" || exit 1

if [ -t 0 ]; then
  TTY="-it"
else
  TTY="-i"
fi

NETWORK_MODE=""
if [ -n "${SEALR_API_CONTAINER:-}" ]; then
  NETWORK_MODE="--network container:$SEALR_API_CONTAINER"
  URL="http://localhost:8080"
fi

exec docker run --rm $TTY $NETWORK_MODE \
  --user "$(id -u):$(id -g)" \
  --read-only \
  --cap-drop ALL \
  --security-opt=no-new-privileges \
  -e SEALR_HOME=/keys \
  -e SEALR_URL="$URL" \
  -v "$HOST_HOME:/keys" \
  -v "$PWD:/work" \
  -w /work \
  "$IMAGE" "$@"
'
} > "$TMP"

chmod 755 "$TMP"
mv "$TMP" "$INSTALL_DIR/sealr"

echo "Installed $INSTALL_DIR/sealr"
echo "API:   $URL"
echo "Image: $IMAGE"
echo "Next:  sealr init"

case ":$PATH:" in
  *":$INSTALL_DIR:"*) ;;
  *) echo "Note: add $INSTALL_DIR to PATH to run 'sealr' directly." >&2 ;;
esac