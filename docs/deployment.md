# Deployment and recovery

Sealr has two Compose deployment options. Both run PostgreSQL on a private Docker network, a one-shot migration, and separate read-only API and frontend containers running as a non-root user, and keep database state in a named volume. The production stack pulls published images; the development and source-build paths build local images. Use the [usage walkthrough](usage.md) for the client commands and [production.md](production.md) to publish and deploy release images.

| Option | Compose file | Entry point | Caddy |
| --- | --- | --- | --- |
| [Development](#development-option) | `deployment/compose.dev.yaml` | Frontend over loopback HTTP, default `http://localhost:8080` | No |
| [Production](#production-option) | `deployment/compose.prod.yaml` | Caddy HTTPS, default `https://localhost:8443` | Yes |

Initialize credentials once from the repository root with `test -d deployment/credentials || ./deployment/setup.sh`, then run `make build`. The setup script creates random passwords and DSN files in a 0700 directory. Individual files are readable by different container UIDs. Preserve the enclosing permissions. Never commit, publish, or mount the directory into a CLI container.

## Service split

Build the Go API (`sealr-backend:dev`), Node 24 frontend (`sealr-frontend:dev`), and Go CLI (`sealr-cli:dev`) independently with `make build-api`, `make build-frontend`, and `make build-cli`; `make build` builds all three. The API and frontend build contexts contain only their service source. The CLI build uses the repository root to include the backend public protocol, and [.dockerignore](../.dockerignore) excludes local credentials, environment files, Git data, test output, and generated binaries from that context. The CLI depends on the backend's public protocol module and does not import backend implementation. Each runtime is a separate image. The API listens on port 8080 inside its container; the frontend publishes the browser port. Compose sets `SEALR_API_ORIGIN=http://api:8080` and `SEALR_PUBLIC_SCHEME` to `http` in development or `https` behind Caddy. Keep the API private. Only the API receives the runtime DSN and configured bootstrap key.

To upgrade, publish a new release with [production.md](production.md#publish), set `SEALR_IMAGE_TAG` to the new version, and recreate the production stack with `docker compose -f deployment/compose.prod.yaml up -d` (Compose runs the migration service before the API). For a source-build rehearsal, use the build override from [production.md](production.md#deployment). Maintain compatibility with the JSON and form contract. To replace just the frontend after rebuilding, run the same compose command with `--no-deps frontend`. No schema or volume change is required. To roll back, set `SEALR_IMAGE_TAG` to the previous image and recreate the stack, restoring the previous database backup if a migration was destructive. Preserve the volumes. Verify both `/ready` and the browser home page since production readiness checks only the API.

## Development option

The development stack omits Caddy entirely. The frontend publishes the browser, readiness and signed API routes on loopback with plain HTTP for local evaluation and synthetic data only. Do not bind `SEALR_DEV_BIND` to a public interface or use this stack for real secrets.

```sh
docker compose -f deployment/compose.dev.yaml up -d
curl -fsS http://127.0.0.1:8080/ready -w '%{http_code}\n'
```

`SEALR_DEV_BIND` defaults to `127.0.0.1:8080`. The browser frontend is at <http://localhost:8080>. The first visit shows the one-time super-admin setup page; enter the development master key `sealr-dev-master-key` (override with `SEALR_MASTER_KEY`). The CLI accepts plain HTTP only for loopback hosts (`localhost`, `127.0.0.1`, or `::1`). The [Docker wrapper](../sealr-cli/bin/sealr) detects the running development API and joins its network namespace, so no `SEALR_URL` setting is needed for local use. Run `sealr login EMAIL` to import the browser account identity into the CLI; choose a separate local vault passphrase.

## Production option

The production stack puts Caddy in front of the API over HTTPS. Only Caddy publishes a host port; the API stays on the internal Compose networks. Caddy terminates TLS and routes `/ready` and `/v1/project` to the API. All other paths go to the frontend. Database and Caddy state persist in named volumes.

Copy `deployment/.env.example` to `deployment/.env` and set `DOMAIN`, `SEALR_BIND`, `SEALR_MASTER_KEY`, and `SEALR_OPAQUE_SERVER_SETUP` for your deployment, plus `SEALR_IMAGE_TAG` for the release you want. (Compose reads `.env` from the directory containing the Compose file.) Generate the OPAQUE setup once with a published backend image, for example `docker run --rm ghcr.io/moin84/sealr-backend:1.0.0 opaque-setup`; keep the output private and stable across restarts. Publish images first with [production.md](production.md#publish) if they are not already in your registry. The defaults (`DOMAIN=localhost` and `SEALR_BIND=127.0.0.1:8443`) support local evaluation with Caddy's private development CA. `SEALR_MASTER_KEY` is required to complete the first browser super-admin signup; no fallback is provided in production. For a real deployment, use a public domain, trusted certificate, and a long random master key. See [configuration](#configuration).

```sh
export SEALR_IMAGE_TAG=1.0.0
docker compose -f deployment/compose.prod.yaml pull
docker compose -f deployment/compose.prod.yaml up -d
```

To build from source instead, add `deployment/compose.prod.build.yaml` to both commands (see [production.md](production.md#deployment)).

Check readiness over HTTPS. For the default local Caddy CA, extract its certificate and verify without disabling certificate checks. Browsers may warn until the local CA is trusted. Avoid installing development roots globally.

```sh
docker compose -f deployment/compose.prod.yaml exec -T caddy cat /data/caddy/pki/authorities/local/root.crt > .sealr-local.crt
curl --cacert .sealr-local.crt https://localhost:8443/ready -w '%{http_code}\n'
```

The [Docker wrapper](../sealr-cli/bin/sealr) reads that local CA into the private key directory automatically when the production stack is running. Setting `SEALR_URL` selects a remote HTTPS origin with a publicly trusted certificate. Native clients use the host trust store. Plain HTTP is accepted only for loopback development addresses, never for a remote host.

## Configuration

- `deployment/.env.example` lists `SEALR_MASTER_KEY` (first super-admin bootstrap gate), `SEALR_OPAQUE_SERVER_SETUP` (persistent OPAQUE server secret), `SEALR_DEV_BIND` (development frontend, default `127.0.0.1:8080`), `DOMAIN` and `SEALR_BIND` (production Caddy, defaults `localhost` and `127.0.0.1:8443`), and `SEALR_AUDIT_RETENTION`. Production deployments also set `SEALR_IMAGE_TAG` (or override `SEALR_BACKEND_IMAGE`/`SEALR_FRONTEND_IMAGE`); `compose.prod.yaml` pulls those images and does not build them.
- `SEALR_MASTER_KEY` is passed only to the API service. In development it defaults to the documented synthetic value `sealr-dev-master-key`; in production it defaults to empty, which makes setup report that it is not configured. Use a long random value and protect it like any deployment secret. It authorizes only the one-time first browser account and does not encrypt stored data. The setup route closes after the first account exists.
- `SEALR_AUDIT_RETENTION` defaults to `0` (keep audit rows forever). Any other value must be a Go duration of at least `24h`, such as `720h`; invalid values stop the server at startup. Pruning deletes old `audit_log` rows hourly and never touches signed project history or browser accounts.
- PostgreSQL initializes its runtime login on an empty volume. The migration uses the administrative DSN and grants scoped runtime access. Do not regenerate password files against an existing database.
- Database connections use an isolated Docker network without transport encryption. Use verified TLS for a remote database. The production API expects Caddy on the private proxy network.
- Both Compose files use the default project name for the `deployment` directory. Stop one stack before starting the other on the same host, or pass a distinct `-p` project name.

## Browser bootstrap and operator actions

For the browser workspace, open the site after startup. Before any browser account exists, `/` shows the super-admin setup page and asks for `SEALR_MASTER_KEY`, name, email, and password. OPAQUE registration keeps the raw password out of API requests. After creating the super admin, `/` shows the OPAQUE login page and first-account setup is closed. Project admins then invite members from a project page.

Use a trusted operator terminal for CLI identity enrollment. Verify the full public ID independently and replace the placeholder. These examples use the development stack; for production replace `deployment/compose.dev.yaml` with `deployment/compose.prod.yaml`.

```sh
docker compose -f deployment/compose.dev.yaml run --rm --no-deps migrate allow PUBLIC_ID
docker compose -f deployment/compose.dev.yaml run --rm --no-deps migrate disable PUBLIC_ID
```

Disabling prevents API access. Project owners must separately remove that member from each project so clients stop encrypting to the old key. Never reactivate a compromised key. A lost owner key requires restoring an encrypted backup or migrating accessible files to a new project.

## Backup, restore and upgrades

1. Quiesce writes. Capture a consistent custom-format dump with `docker compose -f deployment/compose.prod.yaml exec -T db pg_dump -U postgres -Fc sealr` (use `compose.dev.yaml` for the development stack) directed into encrypted backup storage. Protect database credentials, Caddy keys, client identity backups, and independently verified checkpoints separately.
2. Restore into an isolated, empty database initialized with the required roles. Keep API access disabled. Use `pg_restore --exit-on-error --no-owner -U postgres -d sealr` against the empty target before running migrations. Review account status against recent removals and investigate any missing revisions.
3. Before upgrading, retain the prior image digest and verified backup. Build the replacement image, run the migration service, and restart the API. Confirm readiness and verify project heads from independent clients. Stop writes on any mismatch. Recover the previous image with its compatible database backup in isolation if migration fails.
4. Run a recovery drill before storing real data. This procedure is pending validation. The database cannot restore a lost private key.

Stop a stack with `docker compose -f deployment/compose.dev.yaml down` or `docker compose -f deployment/compose.prod.yaml down`, retaining volumes. Use [the integration checks](testing.md) for separate test stacks.
