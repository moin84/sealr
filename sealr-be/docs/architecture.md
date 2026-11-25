# Architecture

Sealr's backend is a **modular monolith**: one binary and one database, split into business modules with boundaries enforced by the compiler and by tests. Any module could be extracted into its own service later without rewriting its core. The reasoning is in [ADR 0001](adr/0001-modular-monolith.md).

## Repository layout

```
sealr-be/
├── cmd/sealr/main.go            entrypoint: signals, stdio, config, exit code
├── internal/
│   ├── app/                     composition root
│   ├── architecture/            tests that enforce this document
│   ├── platform/                technical building blocks, no business logic
│   │   ├── command/             CLI framework: Command, Router, IO
│   │   ├── config/              environment → Config
│   │   ├── database/            pgx pool, transactions, migrations
│   │   └── terminal/            prompts and hidden input
│   └── modules/
│       ├── audit/               append-only event log
│       ├── identity/            users, super admin, passwords
│       └── keyring/             master key and root key
├── docs/                        this file, configuration, security, ADRs
├── compose.yaml                 shared services
├── compose.dev.yaml             development override
├── compose.prod.yaml            production override
├── .env.dev.example             development settings template
├── .env.prod.example            production settings template
├── Dockerfile                   targets: dev, prod
└── Makefile                     every workflow: make help
```

## Anatomy of a module

Every module has the same shape. `identity` is shown here:

```
internal/modules/identity/
├── doc.go                       package documentation
├── api.go                       public contract: types, errors, interfaces (if any)
├── module.go                    wiring: New(Deps), Commands(), Migrations()
└── internal/
    ├── domain/                  entities, value objects, invariants
    │   ├── doc.go
    │   ├── errors.go            the module's sentinel errors
    │   ├── email.go             one concept per file…
    │   └── email_test.go        …with its test beside it
    ├── application/             use cases
    │   ├── ports.go             interfaces the use cases need
    │   ├── superadmin_dto.go    inputs, outputs and read models
    │   └── superadmin_service.go
    ├── infrastructure/          adapters that implement ports
    │   ├── argon2/hasher.go
    │   └── postgres/
    │       ├── migrations.go    embeds migrations/
    │       ├── migrations/0001_create_users.sql
    │       └── user_repository.go
    └── transport/               ways in from the outside world
        └── cli/
            ├── doc.go
            ├── ports.go         what the commands need
            └── superadmin_command.go
```

### What goes where

| Code | Location |
|---|---|
| Business rules, validation, invariants | `domain/` |
| A use case ("create the super admin") and its transaction | `application/<thing>_service.go` |
| Interfaces a use case depends on (repositories, hashers, other modules) | `application/ports.go` |
| Use case input and output types | `application/<thing>_dto.go` |
| SQL and table mapping | `infrastructure/postgres/<entity>_repository.go` |
| Schema changes | `infrastructure/postgres/migrations/NNNN_<verb>_<object>.sql` |
| Third-party technology (Argon2, file system) | `infrastructure/<technology>/` |
| CLI prompts and flags | `transport/cli/<name>_command.go` |
| HTTP handlers (future) | `transport/http/` |
| What other modules may use | `api.go` |
| Construction and dependency wiring | `module.go` |
| Wiring modules to each other, registering commands | `internal/app/app.go` |
| Anything that is technical and module-agnostic | `internal/platform/<concern>/` |
| Reading environment variables | `internal/platform/config/` only |

## Dependency rules

```
transport ──► application ──► domain
                   ▲
infrastructure ────┘
```

1. **Dependencies point inwards.** `domain` imports only the standard library. `application` imports `domain` and other modules' public packages. `infrastructure` and `transport` import `application` and `domain`, never each other. Only infrastructure may import database drivers.
2. **Modules talk only through public packages.** For example, `identity` uses `keyring.API` and `audit.Recorder`. Go's `internal/` rule turns any reach into another module's internals into a compile error.
3. **`platform` knows nothing about modules**, and nothing imports `internal/app` except `cmd/`.
4. **Each module owns its Postgres schema** ([ADR 0003](adr/0003-schema-per-module.md)). There are no cross-module joins or foreign keys.
5. **Transactions cross modules through `context`.** A use case calls `WithinTx`, and every repository it reaches, in any module, joins that transaction.

## Naming conventions

- **Folders and packages:** short, lowercase, singular, and the package is named after its folder (`postgres`, `cli`, `domain`).
- **Files:** `snake_case.go`, named after the main type or concept they hold (`root_key_repository.go`, `master_key.go`). Avoid generic names like `utils.go`, `helpers.go` or `common.go`.
- **Tests:** `<file>_test.go` next to the file under test. Shared fakes go in `fakes_test.go`. Integration tests are named `*_integration_test.go` and carry `//go:build integration`.
- **Migrations:** `NNNN_<verb>_<object>.sql`, numbered per module and never edited once released.
- **Constructors:** `New<Type>`. A module's constructor is `New(...)`.

## Enforcement

`internal/architecture` runs with `go test ./...` and fails the build when:

- a layer imports one it must not, or domain/application/transport code imports pgx;
- a module imports another module's non-public package;
- `platform` imports a module, or a module imports `app`;
- a module root holds files other than `doc.go`, `api.go` and `module.go`, or uses an unknown layer or adapter folder;
- a Go file name is not snake_case, or a package name differs from its folder.

## Adding a module

1. Create `internal/modules/<name>/` with `doc.go`, `module.go` and, if other modules will call it, `api.go`.
2. Add the layers you need under `internal/`, using the folder names above.
3. Put migrations in `internal/infrastructure/postgres/migrations/`, starting with `CREATE SCHEMA IF NOT EXISTS <name>;`.
4. Wire the module in `internal/app/app.go` and add its `Migrations()` to the migrator.
5. Run `make check`.
