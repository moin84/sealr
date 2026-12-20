# Publish to GHCR and use the images

This guide has two parts: publishing the three production Sealr images to GitHub Container Registry (GHCR), and deploying them with a Docker Compose file and installing the CLI.

The images are:

- `ghcr.io/<owner>/sealr-backend:<version>`
- `ghcr.io/<owner>/sealr-frontend:<version>`
- `ghcr.io/<owner>/sealr-cli:<version>`

`<version>` is a release such as `1.0.0`. The publish script can also add a mutable `latest` tag; pin the version or a digest for reproducible deployments.

## 1. Publish the images to GHCR

Prerequisites:

- Docker with the buildx plugin.
- A GitHub account/org and a personal access token (PAT) with package write permission. For pulling private images later, consumers need a token with read permission.
- A release version. Development versions are rejected so `:dev` images are never published.

### Create a GHCR token

GHCR does not issue tokens itself; create a GitHub personal access token and use it as the GHCR password.

1. Sign in to GitHub and open **Settings → Developer settings → Personal access tokens → Tokens (classic) → Generate new token (classic)**. (If your organization requires fine-grained tokens, use that flow with the appropriate packages permission when available.)
2. Add a note and expiration, and select the scopes: `read:packages` for pulling and `write:packages` for publishing. For an org-owned image, your account must have write access to that org/package; authorize SSO for the org if prompted.
3. Click **Generate token**, then copy the token once (it starts with `ghp_...`). Store it in a password manager or shell environment; do not commit it.
4. Log in with your GitHub username (not email) and the token as the password. You can do it manually:

   ```sh
   echo "$GHCR_TOKEN" | docker login ghcr.io -u <github-username> --password-stdin
   ```

   Or let `publish.sh` do it: set `GHCR_TOKEN` and `GHCR_USER` (or `GITHUB_ACTOR` in Actions) and run the publish command. The script pipes the token to `docker login --password-stdin`, so it is not placed in the command line or logs. Set `SEALR_LOGIN=0` to skip automatic login and use an existing session. The login host is derived from `SEALR_REGISTRY` (`ghcr.io` for `ghcr.io/<owner>`).

An existing token is listed on the same tokens page; its value is not shown, so regenerate or revoke it if it is lost or compromised. GitHub Actions can use the automatic `GITHUB_TOKEN` with `packages: write` and `docker/login-action` instead of a PAT.

2. Publish from the repository root:

   ```sh
   export SEALR_REGISTRY=ghcr.io/<owner>
   export SEALR_VERSION=1.0.0
   sh deployment/publish.sh
   ```

   The script builds and pushes the backend, frontend, and CLI images, then prints the deploy and CLI-install commands. Useful variables:

   | Variable | Default | Purpose |
   | --- | --- | --- |
   | `SEALR_IMAGE_PREFIX` | `$SEALR_REGISTRY/sealr` | Prefix for the three images |
   | `SEALR_PLATFORMS` | current builder | e.g. `linux/amd64,linux/arm64` |
   | `SEALR_PUSH_LATEST` | `1` | Set `0` to publish only the version tag |
   | `SEALR_BUILD_ATTESTATIONS` | `1` | Set `0` to omit provenance/SBOM |

   Example for multiple platforms:

   ```sh
   SEALR_PLATFORMS=linux/amd64,linux/arm64 sh deployment/publish.sh
   ```

   The CLI image is built from the repository root because it embeds the backend public protocol. The script refuses `-dev` versions and never publishes local `:dev` images.

3. Make the packages accessible. After the first push, open the package settings for each image on GitHub and set visibility: public if others should be able to pull without credentials, private otherwise. For private images, anyone deploying must run `docker login ghcr.io` with a token containing `read:packages`.

4. Verify:

   ```sh
   docker buildx imagetools inspect ghcr.io/<owner>/sealr-backend:1.0.0
   docker pull ghcr.io/<owner>/sealr-cli:1.0.0
   ```

Image paths must be lowercase. If you use a different GitHub owner/org, replace `<owner>` everywhere; the shipped `deployment/compose.prod.yaml` defaults to `ghcr.io/moin84/sealr-*`, so either set `SEALR_BACKEND_IMAGE`/`SEALR_FRONTEND_IMAGE` (and the CLI image) or update those defaults.

## 2. Deploy with your Compose file

You will share a Compose file; point its API/frontend image references at the GHCR images and tag you published. For example:

```yaml
api:
  image: ghcr.io/<owner>/sealr-backend:1.0.0
frontend:
  image: ghcr.io/<owner>/sealr-frontend:1.0.0
```

If your Compose file supports environment overrides, set them instead (the shipped `deployment/compose.prod.yaml` uses `SEALR_BACKEND_IMAGE`, `SEALR_FRONTEND_IMAGE`, and `SEALR_IMAGE_TAG`). The CLI is normally installed locally, not run as a Compose service.

1. Install Docker Engine and Compose v2.

2. Create the environment/secrets the compose file expects (domain, TLS binding, master key, OPAQUE server setup, database credentials). Generate the OPAQUE setup once and keep it stable/private. Do not regenerate credentials against an existing database.

3. Pull and start:

   ```sh
   docker compose -f <your-compose-file>.yaml pull
   docker compose -f <your-compose-file>.yaml up -d
   docker compose -f <your-compose-file>.yaml ps
   ```

   Check readiness through the public URL (for example `https://<domain>/ready`) or the API health endpoint. If the stack uses Caddy with a private CA for local evaluation, trust that CA only in the relevant client/browser.

4. Complete the one-time super-admin setup in the browser, then use the application:

   - Create a project by name. There is no admin-email field on creation.
   - Open the project as super admin. The members list has an **Add member** button at the top right. Accepted members show **Active**; pending invitations show **Invited** until the person joins. Invitation links can be copied.
   - This page intentionally has no member update/removal or project rename. Archive a project to hide it from the project list and direct access; its data is retained.
   - Update your account password from the user menu.

5. Install the CLI with one command (replace the domain and, if needed, the branch):

   ```sh
   curl -fsSL https://raw.githubusercontent.com/moin84/sealr/main/sealr-cli/install.sh \
     | SEALR_URL=https://sealr.example.com sh -s --
   ```

   For a private package, run `docker login ghcr.io` first. Pin a version with `SEALR_CLI_IMAGE=ghcr.io/<owner>/sealr-cli:1.0.0`. Add `~/.local/bin` to `PATH` if needed. Then:

   ```sh
   sealr init
   ```

   An operator enrolls the printed public ID with the backend `migrate allow PUBLIC_ID` command (use the service/command from your compose file). The CLI keeps identities in `~/.sealr`; reinstalling it is non-destructive.

6. Operate:

   - Back up the database, deployment credentials, and client identities (`~/.sealr`, passphrases, verified checkpoints) before upgrades. The database cannot restore a lost client key.
   - To upgrade, publish a new version, update the image tag/reference in the compose file, and run `docker compose -f <file> up -d`. Compose runs migrations before recreating dependent services. Check readiness and verify project data.
   - To roll back, set the previous image tag/reference and run `up -d`; restore a pre-upgrade database backup in isolation if a migration was destructive.
   - Pin a version or digest rather than `latest` for reproducible deployments.

## Troubleshooting

- **`denied`/unauthorized on pull**: the package is private and the client is not logged in, or the token lacks `read:packages`.
- **manifest unknown**: the tag does not exist, the image path/owner is misspelled, or the version was not published.
- **migration fails**: check the one-shot migration/service logs; do not skip the database backup.
- **readiness fails**: verify the database, migrations, and the API/frontend health; check the compose logs for the failing service.
- **CLI cannot reach the API**: use the public HTTPS origin (or the correct dev container/network mode) and ensure the user is enrolled.