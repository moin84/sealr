# Browser and CLI secrets

## Status

**Implemented; full Compose browser/CLI verification remains.** Browser signup and login use OPAQUE. Browser and CLI unlock the same portable Ed25519/X25519 identity. The browser has working Secrets and Members tabs, client-encrypted snapshots, signed history previews and restore, project-key grants, signed role changes, and member removal. Removal creates a fresh project key, re-encrypts current environment snapshots, wraps the key for remaining key-holders, and commits the signed event with workspace access removal in one transaction. The CLI has `sealr login EMAIL` and uses the same v2 event and AES-GCM snapshot format. Isolated PostgreSQL coverage exercises signup, writes, role changes, key rotation, and removal.

The full Compose browser/CLI test was not run because the named Compose workflow force-recreates services and clears database rows; the automatic approval review rejected that operation.

## Purpose and package responsibilities

- `sealr-backend/protocol/identity` defines the portable account identity bundle and its encryption under the OPAQUE export key.
- `sealr-backend/protocol/projects` defines v2 signed events, AES-256-GCM environment snapshots, age-wrapped project keys, and membership transitions.
- `sealr-backend/internal/modules/authentication` owns OPAQUE server setup and one-use login exchanges. `sealr-backend/app/opaque.go` connects signup/login to account, invitation, principal, and session persistence.
- `sealr-backend/internal/transport/httpapi` exposes OPAQUE and session-bound secrets APIs. The browser secrets endpoint checks that the logged-in account's public identity matches the signing identity and that the account currently belongs to the project.
- `sealr-frontend/src/shared/crypto.js` and `src/features/projects/secrets/secrets-ui.js` create/unlock browser identities, sign requests, wrap keys, encrypt/decrypt snapshots, display event history, and append restores.
- `sealr-cli/internal/identity` imports the portable bundle. `sealr-cli/login.go` performs OPAQUE login and stores that identity in the local encrypted CLI vault. CLI project commands use the v2 history and snapshot format.

## Usage

1. The operator configures `SEALR_MASTER_KEY` and a stable private `SEALR_OPAQUE_SERVER_SETUP`. Generate the latter once with `sealr-backend opaque-setup`; preserve it across restarts and backups.
2. The first browser signup uses the master key to create the super-admin OPAQUE account. Later account creation requires an invitation.
3. Create a project, open its **Secrets** tab, choose an environment, enter a JSON object with string values, and save. Plaintext is encrypted in the browser before the request. The page displays the current signed checkpoint.
4. A project admin can grant the project key to an active member whose account has completed OPAQUE signup. The key is wrapped to that account's public encryption identity.
5. In the CLI run `sealr login EMAIL`, enter the account password, then choose a separate local vault passphrase. Use `sealr trust PROJECT CHECKPOINT` with the checkpoint shown in the browser before pulling or editing project history.

History entries can be restored from the browser; restore appends a new signed snapshot event. CLI `rollback` remains available for selective file changes.

## Trust boundaries, permissions, and data exposure

OPAQUE password messages and proofs cross the network; the raw password does not. The OPAQUE export key stays in client memory/session storage and encrypts the private identity bundle. The CLI stores its imported identity under a separate local passphrase. Private signing keys, private age identities, project keys, and decrypted values must not be logged or sent to the backend.

The browser API accepts only a signed v2 event matching the account session's identity, with current workspace membership and role checked by the server. The project protocol enforces admin/editor/viewer permissions on the signed history. The server stores account identity ciphertext, public identities, key envelopes, snapshot ciphertext, event authors, environments, timestamps, revision sizes, and access patterns. It does not receive plaintext snapshot values or project keys.

The browser editor currently accepts a JSON object of string values rather than presenting individual key/value rows. History lists every signed create, grant, role, removal, and snapshot event with timestamp and author; snapshot entries preview previous values on demand and can be restored as a new signed event. It does not show key-level diffs. A removed member may have retained previously downloaded plaintext or data protected by an old project key.

## Configuration and failures

- `SEALR_MASTER_KEY`: first-account bootstrap gate only; it is not an encryption key.
- `SEALR_OPAQUE_SERVER_SETUP`: stable OPAQUE server setup secret. Losing it prevents authentication to existing OPAQUE records.
- `SEALR_PASSWORD_FILE`: optional private file for CLI account login automation.
- `SEALR_PASSPHRASE_FILE`: optional private local vault passphrase file for automation.
- `SEALR_URL`: HTTPS origin, or loopback HTTP for disposable development.

Wrong passwords, tampered identity bundles, invalid signatures, wrong project/environment ciphertext, stale parents, missing key grants, expired sessions, and denied workspace membership fail closed. A missing local identity backup cannot be recovered by the server. A project member without a key grant can access workspace metadata but cannot decrypt Secrets.

## Upgrade and recovery

The numbered migration `transition/001_opaque_identity_reset` intentionally clears legacy accounts, sessions, projects, invitations, memberships, signed events, principals, nonces, and audit rows once. It preserves schemas and the migration ledger, and normal startup does not repeat it. This deletion was explicitly requested. Backups made before this transition retain legacy data and require the old application version for interpretation; do not restore one into the new version and run it as current data.

Back up `identity.age` and verified project checkpoints on the client, and preserve the OPAQUE server setup with the database backup. Recovery from a database-only backup cannot recover plaintext secrets or private keys. Password reset, account recovery, identity-key rotation, and a complete cross-client recovery drill remain unimplemented.

## Verification

- `TestBrowserCryptoInterop` validates browser-created identity bundles, key envelopes, snapshots, event signatures, and signed requests against Go.
- `TestOpaqueWorkspaceSignupLogin` exercises OPAQUE invitation signup/login and identity decryption.
- `TestPostgres` covers the one-time reset behavior, OPAQUE signup, session-bound signed project creation/snapshot writes, plaintext exclusion from event storage, signed role updates, key-rotating member removal, atomic workspace changes, and migration behavior.
- Frontend tests cover `TestProjectShowsClientEncryptedSecretsTab` and accessible tab switching/keyboard navigation; `tests/opaque-postgres.sh` runs the app integration test against a disposable PostgreSQL container.
- `tests/opaque-smoke.mjs` covers live frontend signup/login, browser project creation, signed encrypted snapshot writes, decrypt/readback, and a synthetic plaintext request-body check. It is run by `tests/browser-secrets.sh` in the Compose integration scripts.

Verified commands for this change: `make test`, `tests/opaque-postgres.sh`, `make build-api build-cli`, and browser/Go interoperability checks. `make integration` remains unverified in this workspace because the automatic approval review rejected its forced recreation and database-clearing workflow. Independent protocol review, browser/CLI cross-process smoke, and recovery drills are still required before production use.
