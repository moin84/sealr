# Production images and CLI

This guide covers publishing the three production Sealr images, deploying them with Docker Compose, and installing the CLI with one command. Development images (`sealr-backend:dev`, `sealr-frontend:dev`, `sealr-cli:dev`) are local-only and are never published.

The default registry path below uses `ghcr.io/moin84`; replace it with your registry and organization. The same layout works for any registry that supports Docker v2 and, for multi-platform builds, buildx attestations.

## Quick path

```sh
# 1. Publish a release (once per version)
export SEALR_REGISTRY=ghcr.io/moin84 SEALR_VERSION=1.0.0
sh deployment/publish.sh

# 2. Configure the server once (DOMAIN, SEALR_MASTER_KEY, OPAQUE setup, SEALR_IMAGE_TAG)
cp deployment/.env.example deployment/.env
test -d deployment/credentials || ./deployment/setup.sh

# 3. Deploy the published images
export SEALR_IMAGE_TAG=1.0.0
docker compose -f deployment/compose.prod.yaml up -d

# 4. Install the CLI and create an identity
curl -fsSL https://raw.githubusercontent.com/moin84/sealr/main/sealr-cli/install.sh \
  | SEALR_URL=https://sealr.example.com sh -s --
sealr init
```

Then complete the one-time super-admin setup in the browser, enroll the public ID with `migrate allow PUBLIC_ID`, and create a project. See the sections below for security, upgrades, and recovery.

## Published artifacts

| Service | Default image | Tags |
| --- | --- | --- |
| API | `ghcr.io/moin84/sealr-backend` | `<version>`, `latest` |
| Frontend | `ghcr.io/moin84/sealr-frontend` | `<version>`, `latest` |
| CLI | `ghcr.io/moin84/sealr-cli` | `<version>`, `latest` |

`<version>` is a release version such as `1.4.0`. With `SEALR_PLATFORMS` set, images can be built for multiple platforms (for example `linux/amd64,linux/arm64`). Provenance and SBOM attestations are enabled by default. `latest` is mutable; pin `<version>` or a digest for reproducible deployments.

## Publish

Prerequisites:

- Docker with the buildx plugin and a working builder.
- Registry credentials: run `docker login "$SEALR_REGISTRY"` when the registry requires auth.
- A release version. Development versions (`*-dev`) are rejected so development images cannot be published by accident.

From the repository root:

```sh
export SEALR_REGISTRY=ghcr.io/moin84
export SEALR_VERSION=1.0.0          # or omit to use the latest git tag
sh deployment/publish.sh
```

Useful options:

| Variable | Default | Purpose |
| --- | --- | --- |
| `SEALR_IMAGE_PREFIX` | `$SEALR_REGISTRY/sealr` | Prefix for the three images |
| `SEALR_PLATFORMS` | current builder platform | Comma-separated target platforms |
| `SEALR_PUSH_LATEST` | `1` | Set `0` to publish only the version tag |
| `SEALR_BUILD_ATTESTATIONS` | `1` | Set `0` to omit provenance/SBOM |
| `SEALR_ALLOW_DEV` | `0` | Allow a `-dev` version (not recommended) |

The script builds and pushes the backend, frontend, and CLI images, then prints the exact deploy and CLI-install commands. The CLI image is built from the repository root because it embeds the backend public protocol. Build contexts exclude credentials, `.env` files, Git data, and generated output.

Verify a publish before deploying:

```sh
docker buildx imagetools inspect ghcr.io/moin84/sealr-backend:1.0.0
```

Only production images are built by this script. To build from source for a local rehearsal, use the build override described under [Deployment](#deployment).

## Deployment

The production Compose file pulls published images. It does not build them.

1. Install Docker Compose v2.

2. Create the environment file and credentials once:

   ```sh
   cp deployment/.env.example deployment/.env
   test -d deployment/credentials || ./deployment/setup.sh
   ```

   `deployment/.env` must contain at least:

   - `DOMAIN` — the public hostname.
   - `SEALR_BIND` — where Caddy listens (default `127.0.0.1:8443`; use `0.0.0.0:443` or a host port mapping behind your firewall).
   - `SEALR_MASTER_KEY` — a long random value. It gates the one-time browser super-admin signup; it is not an encryption key.
   - `SEALR_OPAQUE_SERVER_SETUP` — generated once and kept stable/private. Generate it with the published backend image:

     ```sh
     docker run --rm ghcr.io/moin84/sealr-backend:1.0.0 opaque-setup
     ```

   - `SEALR_IMAGE_TAG` — the version to deploy (for example `1.0.0`).

   Do not regenerate credentials against an existing database. Keep `deployment/credentials` private and out of version control and CLI containers.

3. Pull and start the stack:

   ```sh
   export SEALR_IMAGE_TAG=1.0.0
   docker compose -f deployment/compose.prod.yaml pull
   docker compose -f deployment/compose.prod.yaml up -d
   ```

   `compose.prod.yaml` defaults to `ghcr.io/moin84/sealr-backend` and `ghcr.io/moin84/sealr-frontend`. If you published under a different prefix, use the full image references printed by `publish.sh` (or set `SEALR_BACKEND_IMAGE`/`SEALR_FRONTEND_IMAGE`). The CLI is installed separately and uses the CLI image printed by the same script.

   Compose runs the one-shot migration before the API and waits for it to succeed. Check readiness through Caddy:

   ```sh
   docker compose -f deployment/compose.prod.yaml exec -T caddy \
     cat /data/caddy/pki/authorities/local/root.crt > .sealr-local.crt
   curl --cacert .sealr-local.crt "https://$DOMAIN/ready" -w '%{http_code}\n'
   ```

   For a public domain with a trusted certificate, use `https://$DOMAIN/ready` without `--cacert`. For local evaluation with Caddy's private CA, browsers may warn until that CA is trusted; do not install development roots globally.

4. Complete the one-time super-admin setup in the browser, then create projects and invite members. Project secrets remain client-encrypted; the browser stores signed ciphertext and key envelopes.

5. Keep only Caddy's port publicly reachable. The API and database stay on internal Compose networks. If you use a remote database, use verified TLS and do not expose PostgreSQL.

To build from source for a rehearsal instead of pulling, add the build override explicitly:

```sh
docker compose -f deployment/compose.prod.yaml \
  -f deployment/compose.prod.build.yaml build
docker compose -f deployment/compose.prod.yaml \
  -f deployment/compose.prod.build.yaml up -d
```

The development stack (`deployment/compose.dev.yaml`) builds local dev images and is for synthetic data only.

## Install the CLI with one command

Requirements: Docker and a shell. The installer pulls the CLI image if it is missing, installs a launcher and runtime into `~/.local/bin` (override with `--install-dir` or `SEALR_INSTALL_DIR`), and smoke-tests the install.

One-liner from any directory:

```sh
curl -fsSL https://raw.githubusercontent.com/moin84/sealr/main/sealr-cli/install.sh \
  | SEALR_URL=https://sealr.example.com sh -s --
```

Replace the URL and, if needed, the branch with your repository ref. Pin a published version instead of `latest`:

```sh
curl -fsSL https://raw.githubusercontent.com/moin84/sealr/main/sealr-cli/install.sh \
  | SEALR_URL=https://sealr.example.com \
    SEALR_CLI_IMAGE=ghcr.io/moin84/sealr-cli:1.0.0 sh -s --
```

From a checkout, the equivalent is:

```sh
SEALR_URL=https://sealr.example.com sh sealr-cli/install.sh
```

Add `~/.local/bin` to `PATH` if it is not already there. If the registry requires auth, run `docker login` first.

For the Caddy-free development stack, install against the running API container:

```sh
SEALR_API_CONTAINER=$(docker compose -f deployment/compose.dev.yaml ps -q api) \
  sh sealr-cli/install.sh
```

Then use the CLI:

```sh
sealr init          # prints your public ID; keep identity.age and the passphrase safe
```

An operator enrolls that public ID:

```sh
docker compose -f deployment/compose.prod.yaml run --rm --no-deps \
  migrate allow PUBLIC_ID
```

Replace `PUBLIC_ID` with the full ID. Then create or join a project following [docs/usage.md](usage.md) and [docs/cli.md](cli.md). A browser account can also be imported with `sealr login EMAIL`.

Reinstalling the CLI with a new image is non-destructive: identities and verified checkpoints live in `~/.sealr`, not in the image.

## Upgrade and rollback

1. Publish a new version with `deployment/publish.sh`.
2. Set `SEALR_IMAGE_TAG` to the new version and run `docker compose -f deployment/compose.prod.yaml up -d`. Compose runs migrations through the one-shot `migrate` service before restarting the API.
3. Check `/ready` and verify project heads from an independent CLI client. Stop writes on any mismatch.
4. To roll back, set `SEALR_IMAGE_TAG` to the previous version and run `up -d`. Keep an encrypted database backup from before the upgrade. If a migration was destructive (the project currently uses append-only migrations), restore that backup in isolation instead.

Pin by digest when you need bit-for-bit reproducibility. The publish output and `docker buildx imagetools inspect` provide digests; set `SEALR_BACKEND_IMAGE`, `SEALR_FRONTEND_IMAGE`, or the CLI image to the digest reference.

The database cannot restore a lost client private key. Back up `identity.age`, passphrases, and independently verified checkpoint files separately from database and Caddy credentials.

## Production-only guardrails

- `deployment/publish.sh` refuses development versions and builds only the backend, frontend, and CLI production images.
- `deployment/compose.prod.yaml` pulls published images and never builds them. `deployment/compose.prod.build.yaml` is the explicit override for source builds.
- Images contain no plaintext secrets or private keys. Secrets remain encrypted on the client; the server stores signed history and ciphertext.
- `SEALR_MASTER_KEY` authorizes only the first browser account. It is not a data-encryption key. Keep it separate from database and Caddy credentials.