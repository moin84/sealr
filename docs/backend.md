# Backend and protocol

The backend is an independent Go service. [sealr-backend/cmd/sealr](../sealr-backend/cmd/sealr/main.go) starts the API or runs migration and identity-operator commands. The [composition root](../sealr-backend/app/application.go) wires modules and controls transactions. The separate `sealr-cli/` binary handles developer secret commands and imports only the backend's public protocol package.

## Module ownership

| Module | Responsibility and API | Persistence |
| --- | --- | --- |
| [Identity](../sealr-backend/internal/modules/identity/) | Register or disable public identities and require an enabled account under a transaction lock | `principals` |
| [Authentication](../sealr-backend/internal/modules/authentication/) | Verify the signed request and consume its nonce once | `requests` |
| [Projects](../sealr-backend/internal/modules/projects/) | Authorize reads and writes, apply membership transitions and validate target accounts | Reconstructs state from signed events through its History interface |
| [Revisions](../sealr-backend/internal/modules/revisions/) | Lock the project stream, load ordered revisions, reject gaps and append a revision | `events` |
| [Audit](../sealr-backend/internal/modules/audit/) | Emit access outcomes and operator enrollment results using a restricted set of fields; persist append-only access metadata and prune by retention | `audit_log`, standard error |
| [Accounts](../sealr-backend/internal/modules/accounts/) | OPAQUE account records, encrypted identity bundles, browser sessions, and account reads | `web_users`, `web_sessions` |
| [Workspace](../sealr-backend/internal/modules/workspace/) | Project slugs, membership roles, project isolation, email invitations with single-use codes, and requests for project-key grants | `web_projects`, `web_members`, `web_invitations`, `web_key_requests` |

The API process owns browser session validation, CSRF checks and authorization. The separate frontend consumes JSON from the API and owns HTML and assets. [TestModuleBoundaries](../sealr-backend/architecture_test.go) rejects frontend imports throughout backend implementation code.

The [HTTP adapter](../sealr-backend/internal/transport/httpapi/) calls the application through interfaces. The [database platform](../sealr-backend/internal/platform/database/) supplies transactions and the migration ledger. The one cross-module `transition/001_opaque_identity_reset` migration lives there because it intentionally removes legacy records from every module once; it preserves schema and migration records. The application connects transaction-bound module implementations. The composition root uses each module’s `api` package. Go’s nested `internal` directories restrict implementation imports to their owner. Domain and application packages appear where the module has distinct rules or use cases. SQL and migrations live with the infrastructure adapter. HTTP presentation stays in the shared transport and uses application contracts. See the [module boundary decision](adr/001-module-boundaries.md).

The server, browser and CLI share [membership policy](../sealr-backend/protocol/projects/history_v2.go), [snapshot validation](../sealr-backend/protocol/projects/snapshots.go), and signature verification. Browser secrets requests are bound to the OPAQUE account session and current workspace member role. Browser role changes and removals pass through the signed secrets API; the event append and workspace membership update share one transaction. Removal also commits rotated snapshots and new key envelopes. Browser workspace contracts and error values live in [protocol/web](../sealr-backend/protocol/web/web.go).

## Request lifecycle

1. The HTTP adapter bounds and decodes the request. Authentication verifies its signature and timestamp before obtaining a database connection.
2. In the first transaction, identity confirms enrollment and authentication claims the nonce. A rejected project operation still consumes that nonce.
3. In a second transaction, projects rechecks the actor, requests a locked history from revisions, and verifies the log. A grant checks the recipient. Removal remains possible for an already disabled account.
4. A write appends exactly one signed event. Failure rolls back the transaction. A read returns only authorized history. Audit records the verified actor, project, operation type, HTTP result, and time in an append-only `audit_log` table and in a single-line stderr record. It never receives file contents, request bodies, headers, or private keys. Audit storage failure is logged without failing the request. Operator logs identify the target and outcome but cannot attribute a local command to an individual operator. `SEALR_AUDIT_RETENTION` optionally deletes old audit rows (minimum 24 hours); commit history is never pruned.

## Browser request lifecycle

1. The HTTP adapter parses size-limited form bodies, validates the CSRF cookie/field pair, and reloads the session from the hashed cookie token before protected routes.
2. Setup is available only while no account exists. OPAQUE registration starts after the master key gate succeeds; the API stores the registration record and encrypted identity bundle, then creates the super-admin account and session. Once any account exists, first-account setup returns a conflict.
3. OPAQUE registration and login establish account credentials without sending the password to the API. Signup stores the registration record, public identity ID, and encrypted private identity bundle. Successful login creates a random 256-bit session token and stores only its SHA-256 hash with the CSRF value and expiry.
4. Project, invitation, and project-key access-request actions re-read membership inside the transaction. Only project admins can create invitations and view key-access requests. A key request locks the signed project stream and is accepted only if the active member's identity has no current key grant. Granting the key resolves the request in the same transaction as appending the signed event. Invitation acceptance locks the pending code row, creates the account or verifies the signed-in account's email, adds the membership, marks the code accepted, and creates a session in one transaction. Reuse and duplicate memberships fail.
5. Project slugs are generated from names and allocated under a transaction advisory lock; collisions receive a numeric suffix. Project members list their assigned projects. Super admins list all active projects and can create or rename them. Creation requires the first project admin’s email, and the workspace stores the project and invitation atomically without adding a membership for the creator.

The browser Secrets API reads and appends signed v2 `events` rows. Both the browser and CLI endpoints deny project history reads and writes by identities linked to super admin accounts. The `super admin cannot access secret history or write snapshots` subtest in `TestPostgres` exercises both endpoints. It binds signing IDs to OPAQUE accounts and checks active workspace membership and role. The service stores encrypted project-key envelopes and snapshots only. API stdout logs method, matched route template, response status, and duration; route templates prevent invite codes from appearing in logs. Request bodies, query strings, cookies, and secret values are not logged. View with `docker compose -f deployment/compose.prod.yaml logs -f api`.

## HTTP contract

- `GET /` returns private JSON for the browser workspace (setup, login, or project home). `GET /ready` checks database and table availability. A 503 response contains no database diagnostics.
- Internal form and page routes include `GET /setup`, `GET /login`, `POST /logout`, `POST /projects`, `GET /projects/{slug}`, `POST /projects/{slug}/invite`, `POST /projects/{slug}/secret-access-request`, member role/removal actions, and `GET|POST /invite/{code}`. OPAQUE signup/login use `POST /api/opaque/registration/{start,finish}` and `POST /api/opaque/login/{start,finish}`; browser secret reads and writes use `POST /api/projects/{slug}/secrets`. Raw-password setup, login, and password-change routes are not registered. See [frontend](frontend.md#browser-workspace) for behavior. CSRF failures return 403; invalid or unauthorized operations return generic 4xx responses without project details.
- `POST /v1/project` accepts the JSON `projects.Request` defined in [request.go](../sealr-backend/protocol/projects/request.go). A nil Append reads the log. A signed event requests a write. Success returns the full ordered log. The endpoint caps request bodies at 1 MiB and permits eight operations concurrently per process.
- Invalid bodies return 400. Rejected identities, duplicate nonces and authorization failures return 403. Parent conflicts return 409. The history limit returns 413. Busy instances return 429. Database failures return 503.

A registered identity can create a project and becomes its only owner. Readers can fetch history. Editors additionally publish encrypted files. Owners also change membership. Each project uses a single chain across all environments. Every write binds the author, project, parent hash, membership change and encrypted files. Concurrent writes serialize under a transaction-scoped PostgreSQL advisory lock. Runtime permissions exclude updates and deletes on events.

Project limits are 32 members, 4,096 events, and 16 MiB of serialized history, whichever applies first. A full project rejects all new events, including membership changes. Disable compromised identities immediately and migrate to a new project before reaching capacity. Full replay is intended for small deployments.

Configure `SEALR_DSN_FILE` with a protected PostgreSQL connection string file. See [deployment](deployment.md) for migration and recovery. Run `cd sealr-backend && go test ./...` for backend checks and [tests/postgres.sh](../tests/postgres.sh) for transaction and policy checks.

## Schema evolution

Each module embeds numbered SQL files. The first migration adopts the previous Sealr tables in place using idempotent DDL. It assumes a compatible existing schema. It does not verify independently modified tables. The new migration ledger records names and checksums. The migration command serializes installers and applies pending steps atomically. A checksum mismatch aborts the batch. Restore the original SQL and introduce a new numbered change. Never repair a mismatch by deleting the ledger.

The browser workspace adds module-owned migrations for accounts and workspace data. The OPAQUE transition adds account identity records and performs the user-approved one-time reset of account, workspace, invitation, event, principal, request, and audit rows. The migration is checksum-tracked and never repeats after its ledger entry is recorded. Backups from before this migration contain legacy data and must be treated as legacy deployments.

Identity migration `002_enrollment_write` grants the restricted `sealr` runtime role insert and update access to `principals`, which OPAQUE signup needs to enable a newly registered identity. It does not grant delete or schema access. The isolated PostgreSQL test executes enrollment twice under `SET LOCAL ROLE sealr` to cover insert and conflict-update behavior.

Workspace migration `003_secret_access_requests` adds one pending project-key request per active member. Requests contain account and project metadata only, never secret values or key material. Only project admins receive the pending request list. A key grant resolves its request atomically with the signed event; member removal deletes that member's request. Repeated requests while pending are idempotent, and an account that already has a current signed key grant cannot submit another request.

Use the existing migration command and [backup procedure](deployment.md#backup-restore-and-upgrades) before upgrading. The user-approved OPAQUE transition intentionally clears legacy account and project data once; it is not an in-place compatibility upgrade. New databases and upgraded databases then use the same migration ledger and current API contract.

Workspace migration `004_initial_admin_invitation` identifies the pending invitation shown in project settings. Existing memberships and events retain their data. Follow the [project administration upgrade steps](frontend.md#project-administration) before changing access on an existing instance.
