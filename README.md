# Sealr

A free, self-hosted secret manager for developers: a web dashboard plus a CLI for keeping `.env` files encrypted, shared and versioned.

- **Projects → environments → files.** Each project has folders such as `prod`, `staging` and `dev`. Each folder holds files such as `.env.backend`, and each file holds the keys.
- **Roles per project:** admin, can update & view, view only. The super admin has full access everywhere.
- **Git-like history:** every change is a commit with an author, a time and a diff. You can undo or revert any change, and the hash chain detects tampering.
- **Encrypted at rest** with per-project keys. Plaintext is never written to the database or to logs.

## How a secret is protected

```
sealr add -k API_KEY -v sk_live_…
        │
        │  1. HTTPS (TLS 1.2+). The CLI refuses plain http except for localhost
        │     and never follows redirects.
        ▼
  sealr-server ── checks session + project role
        │
        │  2. Envelope encryption, in locked memory (memguard):
        │     MASTER_KEY ──unwraps──▶ project DEK ──AES-256-GCM──▶ value
        │     AAD = project | file | commit | key, so a ciphertext copied
        │     anywhere else fails to decrypt.
        ▼
  PostgreSQL: stores only ciphertext, in append-only, hash-chained commits
```

- **MASTER_KEY** (32 bytes) lives only in the server's environment or a Docker secret. It never touches a secret value directly; it only wraps each project's data key (DEK).
- **Each value** is sealed with AES-256-GCM using a fresh random nonce. The value is bound to its project, file, commit and key name.
- **Key rotation:** `sealr-server rotate-master-key` re-wraps every project key in one transaction. Secret values don't need re-encrypting.
- **History:** each commit's hash covers its parent's hash, its author, time, message, and the SHA-256 of every sealed value. Updates to history tables are blocked by triggers. **History → Verify integrity** recomputes the chain.
- **Auth:**
  - Passwords are hashed with Argon2id (64 MiB, t=3).
  - Session tokens are random and stored only as SHA-256 hashes.
  - The web UI uses an `httpOnly`, `Secure`, `SameSite=Strict` cookie with the `__Host-` prefix. The CLI uses a bearer token kept in the OS keychain.
  - Logins are rate-limited per IP, and an account locks for 15 minutes after 10 failed attempts.
  - Invitation codes are 160-bit, stored hashed, single-use, and expire after 7 days.
- **Web hardening:**
  - Strict CSP, CSRF protection (`http.CrossOriginProtection`), `no-store` on every API response, and HSTS.
  - Request bodies are validated against the OpenAPI spec.
  - Every secret read and write goes to the audit log.

Key names (not values) are stored in plaintext so they can be listed and diffed.

## Deploy (Docker Compose)

Requirements: a server with Docker Compose v2.24+ and a domain pointing at it. For a full step-by-step AWS EC2 setup with automatic Namecheap DNS, see [deploy/AWS-EC2.md](deploy/AWS-EC2.md). You need only two files from [`deploy/`](deploy/): `docker-compose.yml` and `.env.example`. The server image is pulled from `ghcr.io/moin84/sealr-server`.

```sh
mkdir sealr && cd sealr
# put docker-compose.yml and .env.example here
cp .env.example .env           # set SEALR_DOMAIN
# create ./secrets with the commands in the SECRETS block of .env
docker compose up -d db
docker compose run --rm sealr migrate up
docker compose up -d
```

Open `https://<your domain>/setup` and enter the code from `secrets/super_admin_code` (`sudo cat secrets/super_admin_code`). Then create the super admin account and name your organization. Until this is done, every page and CLI call answers **No access**, and setup can only be done once.

**Back up `secrets/master_key`.** Without it, the stored secrets cannot be decrypted. Back up the Postgres volume as well.

Secrets never go in `.env`. Each one is a separate mode-400 file in `secrets/`, owned by the container user that reads it. It is bind-mounted read-only under `/run/secrets`, so it never appears in an environment variable or in `docker inspect`. The server container keeps a read-only root filesystem.

### Configuration and sizing

Everything is set in `.env`, and [`.env.example`](deploy/.env.example) documents each option with its default:

- **Resources:** CPU and memory limits per container, the Go memory limit, Postgres `shared_buffers` and `max_connections`, and log rotation. The defaults fit 1 vCPU / 1 GB with about 10 users, and the file includes a preset for large teams.
- **Bring your own database or proxy:** remove `db` or `caddy` from `COMPOSE_PROFILES`. For your own database, put its URL in `secrets/database_url`. For your own proxy, it can reach the server on `SEALR_BIND:SEALR_PORT`.
- **Server behaviour:** rate limits, login lockout, session lifetimes, password hashing cost and audit log retention.

### Migrations are manual

The server never migrates the database by itself. If the schema is behind, `serve` refuses to start and tells you to run the migration:

```sh
docker compose run --rm sealr migrate status
docker compose run --rm sealr migrate up      # apply pending migrations
docker compose run --rm sealr migrate down    # roll back the last one
```

To upgrade: back up the database, set the new `SEALR_VERSION` in `.env`, run `docker compose pull`, then `migrate up`, then `docker compose up -d`.

### Rotating the master key

```sh
docker compose run --rm -T sealr gen-key | sudo tee secrets/master_key.new >/dev/null
docker compose stop sealr
sudo cat secrets/master_key.new | docker compose run --rm -T sealr rotate-master-key --new-key-file /dev/stdin
sudo mv secrets/master_key secrets/master_key.old && sudo mv secrets/master_key.new secrets/master_key
sudo chown 65532:65532 secrets/master_key && sudo chmod 400 secrets/master_key
docker compose up -d sealr
# back up the new key, then: sudo shred -u secrets/master_key.old
```

### Server configuration

The server reads these variables. With Compose, set them in `.env`. The secrets come from `secrets/` as `*_FILE` paths.

| Variable | Default | |
|---|---|---|
| `SEALR_DATABASE_URL` / `_FILE` | required | Postgres URL; set the pool size with `?pool_max_conns=N` |
| `SEALR_MASTER_KEY` / `_FILE` | required | base64 32-byte key (`sealr-server gen-key`) |
| `SEALR_SUPER_ADMIN_CODE` / `_FILE` | required | ≥16 chars; needed once to set up the instance |
| `SEALR_LISTEN_ADDR` | `:8080` | |
| `SEALR_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `SEALR_TRUST_PROXY` | `false` | read the client IP from `X-Forwarded-For` (Compose sets `true`) |
| `SEALR_COOKIE_SECURE` | `true` | set `false` only for plain-http local development |
| `SEALR_TRUSTED_ORIGINS` | | extra origins allowed for cookie requests (comma-separated) |
| `SEALR_WEB_SESSION_TTL` / `SEALR_CLI_SESSION_TTL` | `12h` / `720h` | sliding expiry |
| `SEALR_INVITE_TTL` | `168h` | |
| `SEALR_RATE_LIMIT` / `SEALR_AUTH_RATE_LIMIT` | `600` / `10` | requests per minute per IP; auth covers login, setup, invitations |
| `SEALR_MAX_BODY_BYTES` | `4194304` | |
| `SEALR_MAX_FAILED_LOGINS` / `SEALR_LOCKOUT_DURATION` | `10` / `15m` | account lockout |
| `SEALR_ARGON2_MEMORY_KIB` / `_ITERATIONS` / `_PARALLELISM` | `65536` / `3` / `4` | password hashing cost; OWASP minimum enforced |
| `SEALR_AUDIT_RETENTION` | `0` (keep) | delete audit entries older than this (≥24h); commit history is always kept |

## Using it

**Super admin:**
1. Create projects. Each one gets a unique slug used by the CLI.
2. Click **Add members**, enter an email, and optionally pick several projects with a role for each.
3. Share the one-time code or link that appears.

**Project admins** can manage their own projects only. They can:
- create environment folders and files
- add existing users
- invite new people
- change roles (a project always keeps at least one admin)

**Editors** can add, update and delete keys. They add keys one by one, by choosing a `.env` file, or by pasting one. Every change can be undone right away from the toast, or later from History. **Viewers** can only read.

## CLI

Install from the [releases](https://github.com/moin84/sealr/releases), or build it with `make -C cli build`.

```sh
sealr signup --server https://sealr.example.com   # invitation code → name → password
sealr login  --server https://sealr.example.com   # email → password
sealr logout                                      # revokes the session and removes the local token

sealr projects
sealr get -p billing-api -e prod                  # all keys and values
sealr get -p billing-api -e prod -k API_KEY       # one value, raw (pipe-friendly)
sealr get -p billing-api -e prod -f .env          # overwrite .env with the cloud copy (mode 0600)

sealr add -p billing-api -e prod -k API_KEY -v sk_live_123   # shows the old value and asks before updating
echo -n "$TOKEN" | sealr add -p billing-api -e prod -k API_KEY -v -   # read the value from stdin
sealr add -p billing-api -e prod -f .env          # replace the cloud copy; shows +/~/- and asks first

sealr log    -p billing-api -e prod               # who changed what, when
sealr revert -p billing-api -e prod 9e29891587    # undo a change by its hash prefix
```

- `-e` is the environment folder. If that folder holds more than one file, choose one with `-n`, e.g. `-n .env.backend`.
- `--yes` skips confirmations. Without a terminal, confirmations are refused unless you pass `--yes`.
- In CI, set `SEALR_SERVER` and `SEALR_TOKEN` instead of logging in. `SEALR_NO_KEYRING=1` stores the token in `~/.sealr/credentials` (0600) instead of the OS keychain.
- `.env` values are read literally: `$VAR` is **not** expanded, so `pa$$word` stays `pa$$word`.

The CLI can also run the one-time super admin setup: `sealr signup` against a fresh instance asks for the super admin code.

## Development

Each app is self-contained in its own folder, with its own dependencies, code generation and Makefile.

```sh
cd backend
make dev-db                                   # Postgres on :5432 (Docker)
export SEALR_DATABASE_URL="postgres://sealr:sealr@localhost:5432/sealr?sslmode=disable"
export SEALR_MASTER_KEY=$(go run ./cmd/sealr-server gen-key)
export SEALR_SUPER_ADMIN_CODE=local-dev-admin-code SEALR_COOKIE_SECURE=false
go run ./cmd/sealr-server migrate up
go run ./cmd/sealr-server serve               # API on :8080

cd ../frontend && npm install && npm run dev  # UI on :5173, proxies /api to :8080
cd ../cli && make build                       # bin/sealr
```

```
backend/                Go module: API server
  api/openapi.yaml      API contract (source of truth for all three apps)
  cmd/sealr-server/     serve, migrate, gen-key, rotate-master-key
  internal/
    app/                composition root (wires everything)
    httpapi/            HTTP transport: thin handlers, mappers, middleware/
    identity/           setup, login, lockout, sessions
    project/            projects, members, role checks
    invitation/         multi-project invitations
    secret/             folders, files, commit engine, revert, history, verify
    audit/              audit log
    crypto/  history/   envelope encryption, commit hash chain
    store/  db/         transactions + migrations (goose) + queries (sqlc)
    apperr/ domain/     typed errors, shared value types
  Dockerfile            production image (build from repo root)
cli/                    Go module: `sealr` command (own generated client)
frontend/               React app, organized by feature (src/features/*)
deploy/                 docker-compose.yml + .env.example (the published deployment)
```

After editing `backend/api/openapi.yaml`, regenerate: `make -C backend generate`, `make -C cli generate`, and `npm run gen:api` in `frontend/`.

`make test` in `backend/` runs the unit tests plus the integration tests, which start Postgres through testcontainers and need Docker running.
