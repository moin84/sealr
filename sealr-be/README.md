# sealr-be

The Sealr backend: self-hosted, encrypted secret management. For now it handles bootstrap only: generating the master key, migrating the database and managing the super admin. There is no HTTP server, no RBAC and no frontend yet.

## Quick start

### Development

```sh
cp .env.dev.example .env.dev
make up                 # Postgres on 127.0.0.1:5432
make keygen             # writes bootstrap/master.key; copy it somewhere safe
make superadmin         # creates the super admin and deletes the key file
```

The dev image runs your working copy with `go run`, so code changes take effect without rebuilding.

### Production

```sh
cp .env.prod.example .env.prod && chmod 600 .env.prod   # set SEALR_DB_PASSWORD
make image ENV=prod     # or set SEALR_IMAGE / SEALR_VERSION to the published image
make up ENV=prod
make keygen ENV=prod    # copy bootstrap/master.key offline now
make superadmin ENV=prod
```

Run `make help` for every target. Each environment is a separate Compose project with its own data.

## Commands

| Command | What it does |
|---|---|
| `sealr keygen --out <path>` | Writes a random 256-bit master key (mode 0600). Never overwrites an existing file. `-` writes to stdout. |
| `sealr superadmin` | Applies migrations, then creates the super admin, or offers to update it. Updating requires the master key. Deletes the key file on success. |
| `sealr migrate` | Applies pending migrations. Safe to repeat. |
| `sealr version` | Prints the version. |

`superadmin` flags:

- `--master-key-file`: defaults to `$SEALR_MASTER_KEY_FILE`. If it's empty, the key is prompted for and not echoed.
- `--email`: if omitted, the email is prompted for.
- `--password-stdin`: reads the password from piped input.
- `--yes`: non-interactive mode, acting only on the flags given.

## Documentation

- [Architecture](docs/architecture.md): module layout, what goes where, dependency and naming rules
- [Configuration](docs/configuration.md): environment variables, and the dev and prod environments
- [Security model](docs/security.md): key hierarchy, passwords, audit log, runtime hardening
- [Decision records](docs/adr/)

## Development

```sh
make check              # gofmt, go vet, unit and architecture tests
make test-integration   # end-to-end tests against a throwaway Postgres
make build              # bin/sealr
make docker             # production image
```
