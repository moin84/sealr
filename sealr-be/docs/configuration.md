# Configuration

All configuration comes from environment variables, read only by `internal/platform/config`.

## Environment

| Variable | Values | Default | Effect |
|---|---|---|---|
| `SEALR_ENV` | `development` (`dev`), `production` (`prod`) | `production` | Selects safe defaults per environment (see below). An unset variable never weakens security. |

| Default | development | production |
|---|---|---|
| `SEALR_DB_SSLMODE` | `disable` | `require` |

## Database

Either set each part:

| Variable | Required | Default |
|---|---|---|
| `SEALR_DB_HOST` | yes | |
| `SEALR_DB_PORT` | no | `5432` |
| `SEALR_DB_NAME` | yes | |
| `SEALR_DB_USER` | yes | |
| `SEALR_DB_PASSWORD` | no | |
| `SEALR_DB_PASSWORD_FILE` | no | Reads the password from a file, such as a Docker or Kubernetes secret. Set either this or `SEALR_DB_PASSWORD`, not both. |
| `SEALR_DB_SSLMODE` | no | Per environment (above). One of `disable`, `allow`, `prefer`, `require`, `verify-ca`, `verify-full`. |

or set the whole connection string at once:

| Variable | |
|---|---|
| `SEALR_DATABASE_URL` | A full `postgres://` URL. When set, every `SEALR_DB_*` variable is ignored. |

The URL is built with proper escaping, so passwords may contain any characters.

## Master key

| Variable | |
|---|---|
| `SEALR_MASTER_KEY_FILE` | Default path for `superadmin --master-key-file`. Compose sets it to `/bootstrap/master.key`. |

## Docker Compose environments

Each environment has its own env file and override, and runs as a separate Compose project with its own volumes:

| | dev | prod |
|---|---|---|
| Settings | `.env.dev` (from `.env.dev.example`) | `.env.prod` (from `.env.prod.example`) |
| Override | `compose.dev.yaml` | `compose.prod.yaml` |
| Project / volumes | `sealr-dev` | `sealr-prod` |
| `sealr` image | `dev` target: runs the mounted source with `go run` | `prod` target: distroless, non-root, read-only filesystem, no capabilities |
| Postgres | published on `127.0.0.1:${SEALR_DB_PUBLISHED_PORT}` | not published; internal network only; restarts automatically |

The Makefile picks the environment with `ENV=dev` (the default) or `ENV=prod`.
