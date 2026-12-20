# Concepts carried over from the Sealr prototype

The `Sealr 02/` directory was the previous, server-encrypted prototype. It is a reference only and will be removed. This document records the product, security, workflow, and interface concepts worth keeping, and how each one maps to the current design. Nothing was copied blindly: server-side plaintext usage and encryption keys remain replaced by the client-encrypted protocol. Browser accounts now implement the requested metadata onboarding flow separately from that protocol.

## Product model

| Prototype concept | Current decision |
| --- | --- |
| Projects identified by a short slug | Kept. Project names use the same lowercase slug rules. |
| Environment folders (`prod`, `staging`, `dev`) and files inside them | Adapted. The protocol fixes the three environments `development`, `staging`, and `production`; each environment currently holds one encrypted snapshot. Multiple files per environment would be a protocol change and remains deferred. |
| Keys and values inside an env file | Kept. Keys are plaintext metadata; values exist only inside client-encrypted snapshots. |
| Roles per project (admin, editor, viewer) | Used by the browser and v2 signed project history. Role transitions append a signed event and update workspace state together. |
| Organization, super admin, setup code, invitations | Implemented for the browser workspace in [CONCEPTS.md](../CONCEPTS.md): a one-time environment master-key gate creates the first super-admin account, users sign in with email and password through OPAQUE, projects have a name and generated slug, and project admins create single-use invitation links tied to an email. The master key is only a bootstrap gate, not a server encryption key. |
| Password accounts, sessions, cookies, CSRF middleware | Browser and CLI authenticate through OPAQUE and unlock the same portable identity. The browser uses hashed session tokens, `HttpOnly`/`SameSite=Lax` cookies, CSRF tokens, and logout. Password reset is not implemented. |
| Email invitations and project isolation | Carried into the browser workspace: admins invite by email and role, copy the join link, and invitees sign up with locked email and code. Members only see and operate on their own projects. |

## Encryption and history

| Prototype concept | Current decision |
| --- | --- |
| Envelope encryption with a server master key and per-project data keys | Replaced by client-held Ed25519 identity keys and age X25519 recipients. The service holds no decryption key. |
| Ciphertext bound to project, file, commit, and key | Adapted. Each snapshot is age-encrypted to the current member set; membership changes re-encrypt every current environment in the same signed event. |
| Append-only, hash-chained commits per file | Adapted. Each project has one ordered signed event chain. The event hash covers the parent hash, author, membership transition, and every encrypted snapshot. |
| Revert as a new commit; never rewrite history | Kept as selective rollback: restore only the changed keys from a revision, keeping unrelated later edits. Overlapping later edits stop the rollback. |
| Verify integrity action | Kept. Every client replay verifies signatures, scope, parent links, replacement snapshots, and the trusted checkpoint. An explicit `sealr verify` command reports the result. |
| Key-level history and change preview | Kept for local CLI operations (`keys`, `get`, `set`, `unset`, `diff`, `push`) and in the report history labels. Values stay hidden in previews. |
| Audit log of reads, writes, and administration with retention | Kept in adapted form: durable append-only `audit_log` metadata (`actor`, `project`, operation type, HTTP status, time), plus single-line stderr records and optional `SEALR_AUDIT_RETENTION` pruning. Secret values and request bodies are never written. |

## Developer workflow

| Prototype concept | Current decision |
| --- | --- |
| Single-key commands (`get -k`, `add -k/-v`, stdin input) | Adapted to positional commands: `sealr keys PROJECT ENV`, `sealr get PROJECT ENV KEY`, `sealr set PROJECT ENV KEY [VALUE|-]`, and `sealr unset PROJECT ENV KEY`. A missing value prompts without echo; `-` reads stdin. |
| Whole-file preview with `+`, `~`, and `-` and confirmation | Kept. Previews show key names only; destructive or publishing actions ask for confirmation. |
| Literal dotenv values, no `$VAR` expansion | Kept. Single quotes are literal, double quotes decode common backslash escapes, and inline ` #` comments are stripped for single-line values. |
| Pipe-friendly output and owner-only local files | Kept: `get` prints one raw value, pulls reject symlinks, and writes use mode `0600`. |
| Service tokens for CI | Replaced by signed requests using an enrolled identity in a protected directory. |

## Browser experience

| Prototype concept | Current decision |
| --- | --- |
| First-run super-admin signup with master key, OPAQUE login, home project list, user menu with name/email, logout | Implemented in the server-rendered browser workspace. The home page lists only projects the signed-in member belongs to. |
| Project creation with generated slug and project page | Implemented for browser metadata projects. Slugs use the shared lowercase format and are made unique under a transaction lock. |
| Email and role invitation links with copy control, locked invite email/code signup, roles `admin`, `editor`, `viewer` | Implemented with single-use codes, normalization, project-admin authorization, and isolation tests. Existing accounts join after signing in with the matching email. |
| Interactive secret editing, history, restore, dialogs, audits page | The Secrets tab encrypts/decrypts snapshots in the browser and previews/restores history. Member removal rotates the key and synchronizes signed history with workspace state. A separate audit page is deferred. |
| Dashboard, project overview, environment cards, member roles, revision history, verify status | Kept for the offline report: summary chips, environment cards with revision counts, role-badged member list, labelled signed history, and checkpoint details. |
| Brand and visual language (green forest palette, rounded cards, clear spacing, responsive layout, accessible disclosures) | Kept in the workspace templates and same-origin stylesheet, plus the self-contained report. Workspace scripts only copy invitation links, close the account menu, and guard submit buttons. |

## Operations and deployment

| Prototype concept | Current decision |
| --- | --- |
| One container image, Docker Compose, Caddy HTTPS, PostgreSQL secrets as files, non-root/read-only runtime | Backend, frontend, and CLI are built as separate images. Deployment has two Compose options: development on loopback HTTP without Caddy and production behind Caddy HTTPS. |
| Explicit migration command and startup readiness failure | Kept. Module-owned numbered migrations are checksummed and applied transactionally; the server checks all module tables on `/ready`. |
| Documented configuration and resource defaults | Kept in `deployment/.env.example` and [deployment](deployment.md). |
| Backup, restore, key rotation, recovery runbooks | Backup and restore concepts are kept. Master-key rotation is no longer applicable because the service has no key; client identity backup and recovery drills remain planned. |
| Audit retention janitor | Kept as a background hourly prune when `SEALR_AUDIT_RETENTION` is set (minimum 24 hours). Commit history is never pruned. |
| Signed image releases, SBOM, provenance | Still planned as a release requirement. |

## Concepts deliberately not carried over

- Server-side plaintext handling, project data keys, master-key encryption, and `memguard` keyrings. The browser `SEALR_MASTER_KEY` only gates first-time super-admin signup; snapshots remain client-encrypted.
- Server-rendered decrypted secret tables and browser-side reveal/copy flows.
- Arbitrary folder names or multiple files per environment without a reviewed protocol revision.

## Open follow-ups

- Make browser role/removal actions atomic with signed CLI history, membership changes, and project-key rotation.
- Email verification, password reset, invitation expiry/revocation, and rate limiting/account lockout.
- Durable audit records for browser authentication, project, and invitation actions.
- Owner succession and transferable ownership in the signed protocol.
- Multiple files per environment if the protocol is revised with review.
- Per-identity rate limits, durable operator attribution, backup/recovery drills, and signed release artifacts.
