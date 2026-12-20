# Sealr test plan

The matrix below defines acceptance goals. Partial coverage and remaining work are listed explicitly. Use synthetic credentials only.

## Running the checks

From the repository root run `make test` with Go and Docker. For frontend-only checks use `make test-frontend` or `cd sealr-frontend && node --test` with Node 24. Run `cd sealr-cli && go test . -fuzz FuzzDotenv -fuzztime 5s` for a short parser exercise. Run `govulncheck ./...` from each Go module with the Go vulnerability database.

For Docker tests, initialize the local credentials once as described in [deployment](deployment.md). Run `make integration` with Docker Desktop or a local Linux engine matching the host architecture. It creates or recreates the **sealrcheck** project on loopback port 18443 for the production Caddy stack and the **sealrdevcheck** project on loopback port 18080 for the Caddy-free development stack, and restarts their databases. Reserve those project names and ports for disposable tests. Stop the production test stack with `docker compose -p sealrcheck -f deployment/compose.prod.yaml down`. The development check removes its own stack and volume. The ordinary Go suite skips the live database case. The integration target explicitly runs it.

## Service boundaries

F04 uses [TestFrontendService](../sealr-frontend/test/workspace.test.mjs) for cookie and API forwarding, redirects, scheme handling, escaped errors, signed API pass-through, and asset availability during outages. [tests/browser-secrets.sh](../tests/browser-secrets.sh) runs the browser OPAQUE and secrets smoke against the Compose frontend. [TestModuleBoundaries](../sealr-backend/architecture_test.go) enforces backend import boundaries.

## Backend architecture checks

- [TestModuleBoundaries](../sealr-backend/architecture_test.go) checks Go imports and common SQL table references. It catches direct dependencies and obvious ownership mistakes. It cannot prove isolation for dynamically constructed SQL.
- [TestMalformedEnrollment](../sealr-backend/internal/modules/identity/internal/infrastructure/registry_test.go), [TestProof](../sealr-backend/internal/modules/authentication/internal/application/service_test.go) and [TestMembershipLifecycle](../sealr-backend/internal/modules/projects/internal/application/service_test.go) exercise invalid IDs, expiry, replay, disabled grant targets and removal.
- [TestSequence](../sealr-backend/internal/modules/revisions/internal/infrastructure/journal_test.go), [TestSingleLineRecords](../sealr-backend/internal/modules/audit/internal/infrastructure/log_test.go), [TestAuditRetention](../sealr-backend/app/run_test.go), [TestMissingConfiguration](../sealr-backend/internal/platform/database/database_test.go) and [TestRejectMalformed](../sealr-backend/internal/transport/httpapi/handler_test.go) cover persistence, audit formatting, configuration and malformed HTTP requests.
- [TestNormalization and TestSessionToken](../sealr-backend/internal/modules/accounts/internal/infrastructure/password_test.go) cover name/email validation and token hashing. [TestSlug](../sealr-backend/internal/modules/workspace/internal/domain/slug_test.go) covers project slug generation and suffix truncation. Frontend tests cover page escaping and locked invitation fields.
- `tests/opaque-postgres.sh` runs [TestPostgres](../sealr-backend/app/postgres_test.go) on isolated PostgreSQL. It covers the one-time reset migration and OPAQUE account/session-bound signed secret writes.
- [TestEndpoint](../sealr-cli/remote_test.go) allows HTTPS origins and loopback-only HTTP for development, and rejects remote plain HTTP, credentials, paths, queries, and fragments.
- `make test-crypto-interop` generates a disposable synthetic browser fixture and runs `TestBrowserCryptoInterop` to verify browser account-bundle encryption, Ed25519 signatures, age project-key envelopes, and AES-GCM snapshots against the Go implementation. The fixture is removed by the script.
- `make test-opaque-interop` performs a browser/Go OPAQUE registration and login exchange in stages and verifies the browser's proof and export-key stability in `TestBrowserOPAQUEInteropStages`. The temporary fixture contains synthetic account data and is removed by the script.
- [TestPostgres](../sealr-backend/app/postgres_test.go) exercises migration checksums, the one-time legacy-data reset, OPAQUE signup/login, session-bound signed snapshot writes, plaintext exclusion, key-request eligibility and admin visibility, request resolution in the grant transaction, transactional rollback, concurrent writes, durable append-only audit rows, and readiness against real PostgreSQL. `tests/opaque-postgres.sh` runs it on an isolated disposable database.

## Coverage

| Cases | Evidence and gaps |
| --- | --- |
| F01, F02 | [tests/e2e.sh](../tests/e2e.sh) checks the production stack through Caddy: repeated migrations, readiness, browser first-run setup with master key, database downtime and image UID. Network and mount isolation require review. |
| F03 | [tests/dev.sh](../tests/dev.sh) checks the Caddy-free development stack: no Caddy service, proxied loopback HTTP readiness and frontend, first-run super-admin setup with the development master key, signed client operations, and audit persistence. It rejects non-loopback HTTP in [TestEndpoint](../sealr-cli/remote_test.go). |
| A01, A03 | [TestRequestBinding](../sealr-backend/protocol/projects/history_test.go), [TestProof](../sealr-backend/internal/modules/authentication/internal/application/service_test.go), and TestPostgres cover signed request validation, expiry, and nonce reuse. OPAQUE browser/Go interoperability and the browser smoke cover account authentication. |
| A02, C01 | TestPostgres covers nonmember denial, browser-session identity binding, signed encrypted writes, key-request eligibility and admin visibility, request resolution with a signed grant, and concurrent commits. TestRejectMalformed checks API decoding. Browser role/removal integration still needs end-to-end coverage. |
| S01 | e2e verifies exact bytes, database contents, logs and HTML. TestRecipients checks encrypted output. Wire capture is pending. |
| S02, S04 | [TestAuthorityAndCheckpoint](../sealr-backend/protocol/projects/history_test.go) rejects altered scope, stale history and unauthorized writes. e2e exercises first trust. |
| S03 | e2e tests grants, promotion and removal. TestRecipients rejects nonrecipients. Concurrent removal remains to test. |
| C02–C04 | [TestUndo, TestLocalFiles, TestDotenv, FuzzDotenv and TestKeyEdits](../sealr-cli/cli_test.go) cover selective rollback, overlap, symlinks, file mode, parsing, single-key edits and value decoding. Interactive prompt/stdin input and disk failure injection remain. |
| UI | CLI report tests check escaping and metadata-only content. Frontend tests cover workspace escaping, locked invite fields, project breadcrumbs/slug copy, key/value table filters and action placement, member key requests, client-side history metadata, and tab switching/keyboard navigation. [TestReportExcludesSnapshot](../sealr-cli/cli_test.go) verifies snapshot bytes stay out of reports. |
| R01, R02 | Pending recovery drills and release signing. |


## Cases by phase

| ID | Setup and action | Expected result |
| --- | --- | --- |
| F01 | Start a clean Compose stack, migrate twice, restart, then stop PostgreSQL. | Schema is applied once. Readiness through Caddy changes from 200 to 503 without disclosing connection details. |
| F02 | Run the image as its default user and inspect published ports and mounts. | Non-root process, only Caddy HTTPS exposed publicly in production, only loopback frontend HTTP in development, no client credentials mounted on the server. |
| F03 | Start the development stack with no Caddy and run signed requests over loopback HTTP. | No Caddy service exists, `/ready` and `/` answer on loopback HTTP, signed operations succeed, and non-loopback HTTP origins are rejected. |
| A01 | Repeat operator enrollment and submit one signed request twice. | Enrollment remains unique. Only one request succeeds. |
| A02 | Give one account editor, reader, and no access in three projects. Exercise each endpoint directly with mismatched project, environment, revision, and key IDs. | Only permitted operations succeed. Denials disclose no protected records and leave state unchanged. |
| A03 | Retry requests with expired signatures, disabled identities and missing signatures. | Requests fail before protected data is returned. Audit events contain no tokens. |
| S01 | Push a file with unique synthetic names and values. Pull it as a reader and attempt a write. | Exact bytes round-trip. Reader write fails. Neither marker appears in captured HTTP payloads, database dump, default service output, or service logs. |
| S02 | Supply a revision with an invalid signature, wrong scope, unknown key, or inconsistent membership record. | Client rejects each fixture before replacing any local file or advancing its checkpoint. |
| S03 | Add a member without history access, then remove them during a pending push. | New member receives only fresh keys. A push using the old key after removal fails. Writes resume only after rotation for remaining members. |
| S04 | Present an older or divergent history after a verified pull. Repeat on a fresh client. | Existing client rejects the history. Fresh client requires an independently verified checkpoint. |
| C01 | Submit two different revisions with the same parent concurrently against PostgreSQL. | One commit succeeds. The other reports a conflict. No partial revision remains. |
| C02 | Undo a revision after unrelated edits, then repeat with overlapping edits. | Unrelated edits survive. Overlap stops publication. Prior history remains intact. |
| C03 | Pull to a symlink, cancel an overwrite, and simulate a failed write. | Original files survive, no plaintext temporary file remains, and successful pulls use owner-only permissions. |
| C04 | Parse empty, duplicate, multiline, oversized, and shell-like dotenv entries. | No command executes. Ambiguous edits fail safely. Valid files retain formatting. |
| R01 | Restore a backup on a clean host with and without the recovery keys. | Authorized recovery verifies history and restores file bytes. Database access alone cannot recover plaintext. |
| R02 | Verify the release signature and digest, upgrade an existing stack, and exercise documented recovery. | Untrusted artifacts are rejected. Existing data and access boundaries survive the upgrade and recovery. |

## Verification workflow

- Keep unit tests beside Go code. Use table-driven cases for policy decisions and errors. Use real PostgreSQL for transaction, migration, and concurrency tests. Run end-to-end tests with isolated clients and disposable synthetic data.
- For each Go change, check formatting with `gofmt -l .`, then run `go vet ./...`, `go test ./...`, and `go test -race ./...` on a supported runner. Run `govulncheck ./...` and scan dependencies, repository secrets, and the built image in CI. Follow [Go security best practices](https://go.dev/doc/security/best-practices).
- Fuzz dotenv parsing, signed record decoding, and API input boundaries. Keep minimized failures as regression fixtures. Test protocol interoperability against reviewed vectors.
- Run affected integration and end-to-end cases with every change. Run the full suite, recovery drill, and [security release review](security.md#production-release-criteria) before production release. Record failures and skipped checks explicitly.

## Current verification record

Update this record when running checks. Unit and isolated PostgreSQL coverage does not replace the full Compose browser-to-CLI flow. Independent protocol review, live recovery drills, and production release checks remain pending.

| Command | Result |
| --- | --- |
| `make test` | Passed after browser tabs, history previews, signed member transitions, and CLI OPAQUE/v2 support. Includes vet, Go unit/race tests, frontend tests, publish/installer script tests, and browser/Go crypto and OPAQUE interoperability. |
| `tests/opaque-postgres.sh` | Passed against isolated disposable PostgreSQL, including reset migration, OPAQUE account flow, encrypted writes/plaintext exclusion, role synchronization, key rotation, and atomic member removal. |
| `gofmt -l sealr-backend sealr-cli tests` | Passed as part of `make test`. |
| `make build` | Passed; backend, frontend, and CLI images built successfully. |
| `make integration` | Blocked by automatic approval review because its named Compose workflow force-recreates services and the development script deletes database rows. The browser secrets smoke script is present but has not run against Compose. |
| `make test-crypto-interop` | Passed for the current browser crypto helper and Go protocol primitives. |
| `make test-opaque-interop` | Passed browser/Go OPAQUE registration and login exchange using synthetic values. |
| `sh deployment/publish_test.sh` | Passed with a fake buildx: registry/version validation, dev-version refusal, three image builds, optional latest/attestations/platform flags, and install instructions. |
| `sh sealr-cli/install_test.sh` | Passed with a fake docker: URL validation, pull failure handling, launcher/runtime generation, env overrides, dev container networking, reinstall, and help. |
| Frontend `npm run build && npm test` (Node 24) | Passed: 18/18 tests, including escaping, CSP/external-asset assertions, tab behavior, crypto round-trips, and the manage-page layout/read-only assertions. |
| Backend `go test ./...` | Passed (vet, unit, and build checks). The PostgreSQL-backed `TestPostgres` cases for name-only project creation, super-admin invites/admin roster, archive isolation, and OPAQUE password rotation are added but were not executed here because no isolated PostgreSQL/Docker engine is available. |
| Frontend workspace tests | Updated and extended: name-only create form, super-admin project actions/archive, manage-page members/pending invitations/add-project-admin, and the absence of those controls for regular members. 18/18 pass, including the members-header layout test. |
| Docker/Compose integration (`make integration`, `tests/e2e.sh`) | Not run in this environment because no Docker daemon was available. The suite remains the check for the full browser-to-CLI Compose flow. |
| Browser layout/smoke check (temporary Playwright Chromium harness) | Passed at 1440px and 390px: Add member sits right of the Members heading on the same row, the table/cards follow, there is no horizontal overflow, no member update/remove controls exist, the add-member dialog opens/closes and fits the viewport, and login/password/manage initialize without console or page errors. This harness is verification-only; the committed layout assertions live in `sealr-frontend/test/workspace.test.mjs`. |

No release tag, signed artifact, or external security audit exists. The v2 crypto tests verify isolated primitives only; see [secrets implementation status](secrets-implementation.md).

[TestModuleBoundaries](../sealr-backend/architecture_test.go) checks production imports, module table ownership, and inward dependencies for domain packages.
