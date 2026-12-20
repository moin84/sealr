# Sealr contributor guide

Sealr is a self-hosted secrets manager built with Go, PostgreSQL, Docker, and Caddy. Preserve project-specific read and edit access across development, staging, and production. Encrypt files on the client and sign each change. Keep CLI previews, history, and selective rollback in the independent CLI service.

## Engineering requirements

Follow [PLAN.md](PLAN.md), the [security model](docs/security.md), and the [test plan](docs/testing.md). Keep the Go modular monolith and independently built backend, frontend, and CLI services. Treat security as a release requirement. Describe protections as planned until verified.

### Clarify before assuming

- Do not assume the user's intent, preferred design, or permission from context alone when it is unclear. Ask a concise clarifying question before making a decision that depends on it.
- Do not invent requirements or silently resolve conflicting instructions. Identify the conflict and ask which instruction to follow.
- Do not assume a file, setting, or behavior is unnecessary. Inspect its purpose and references, then ask before removing it when its ownership or intended use is uncertain.

### Every implementation

- Identify the behavior, trust boundaries, and acceptance tests before coding. Record sensitive design decisions and their tradeoffs in the relevant feature document.
- Ship code, automated tests, and updated documentation in the same change. Add a regression test for each bug fix. Use synthetic data only.
- Never call a change complete, say it works, or confirm it is okay until the relevant checks have actually been run. Report the exact commands, outcomes, and any checks not run with the reason.
- Create or update `docs/<feature>.md` with purpose, package responsibilities, usage, configuration, permissions, data exposure, failure cases, and verification steps. Include upgrade and recovery instructions when state changes. Link test IDs to the actual test names. Update the plan when design or scope changes.
- Keep Go packages focused. Use explicit dependencies, small functions, typed errors, and interfaces at the point of use when needed. Keep transport, domain policy, and persistence separate. Access another module's data through its API. Centralize authorization and avoid duplicate security logic.
- Keep private keys and plaintext secrets on the client. Deny access by default. Use maintained cryptographic libraries and review protocol changes before implementation. Never log credentials, secret values, or request bodies.
- Run the applicable checks in the test plan. Report commands, outcomes, and skipped checks with reasons. Keep incomplete work clearly marked.

## Required repository layout

Keep the services in the exact top-level directories `sealr-backend/`, `sealr-frontend/`, and `sealr-cli/`. Each service owns its source code, build configuration, and language manifests inside its directory. Keep deployment configuration in `deployment/`, project documentation in `docs/`, and cross-service tests in `tests/`. Do not place service source or language manifests at the repository root. The backend remains a Go modular monolith. Build and deploy the frontend, backend, and CLI independently. Do not combine them into a distribution image unless the user asks for one.

| Directory | Ownership |
| --- | --- |
| `sealr-frontend/` | Browser UI, templates, styles, static assets, runtime, build files, and presentation tests |
| `sealr-backend/` | API, public protocol, server authorization, persistence, SQL migrations, runtime, build files, and backend tests |
| `sealr-cli/` | Executable entry point, Docker CLI wrapper, private keys, local encryption, previews, sync, rollback, runtime, and build files |
| `deployment/` | Dockerfile, Compose, Caddy, provisioning, and operator scripts |
| `docs/` | Feature documentation, security decisions, and verification records |
| `tests/` | Cross-component integration and end-to-end tests |

Place Go unit tests beside the code they cover. Keep UI presentation separate from business logic. Put every service's source and language manifests inside its named service directory. Only shared deployment, documentation, build orchestration, and cross-service tests belong outside those directories. Keep generated credentials, test outputs, and binaries out of version control and Docker build contexts.

The backend must never import CLI code. The CLI may consume only the backend's public protocol through an explicit service dependency. The CLI must not import backend implementation or startup packages. Keep the frontend independent of backend and CLI source. Services communicate over documented network contracts and pass only presentation metadata to the frontend.

### File removal and restructuring

- Do not assume a file is unnecessary from its name, age, or apparent duplication. Before removing or moving a file, inspect its contents, search all code, build, deployment, test, and documentation references, and confirm whether it is generated, obsolete, or superseded.
- When removing or moving a file, update every reference and run the affected build and tests. Preserve user data, credentials, local environment files, and untracked files unless the user explicitly identifies them for removal.
- Report any proposed cleanup whose purpose or ownership cannot be established. Do not silently delete it.

## Backend modular monolith

Organize backend behavior by business capability under `sealr-backend/internal/modules/`. Use the [module ownership map](docs/backend.md#module-ownership) when changing a feature.

- Keep `sealr-backend/app/` as the composition root. It wires module APIs and coordinates transaction lifetimes. Backend startup code lives under `sealr-backend/cmd/` and calls this package.
- Each module owns its policy or use cases, persistence operations, embedded versioned SQL when needed, and tests. Modules declare narrow interfaces where they consume another capability. Supply implementations in the composition root. Do not import sibling modules or query their tables.
- Keep HTTP parsing, response mapping and limits in `sealr-backend/internal/transport/httpapi/`. Keep infrastructure independent of business modules in `sealr-backend/internal/platform/`.
- Keep signed event validation in `sealr-backend/protocol/projects/` so the CLI and API enforce identical rules through the public protocol dependency. Membership transitions and replacement snapshots must commit together. Keep signature validation before database access and nonce consumption independent of project success.
- Append new numbered migrations in the owning module and register them in order. Never edit an applied migration. Add upgrade coverage to the live PostgreSQL test.
- Update the module ownership map and [architecture checks](sealr-backend/architecture_test.go) when boundaries change. Run `make test` and `make integration` when changing cross-service behavior.
