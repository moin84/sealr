# Sealr security model

Status | Development build with unreviewed protocol and outstanding release requirements
--- | ---
Scope | Local CLI, frontend, API, PostgreSQL, production Caddy, development direct HTTP, image distribution, and recovery

## Boundaries and failure modes

| Threat | Required behavior | Remaining exposure |
| --- | --- | --- |
| Database or backup disclosure | Encrypt complete files and wrap keys on clients. Use signed requests without bearer tokens. | Membership, project names, revision sizes, timestamps, and access patterns remain visible. |
| Compromised API or proxy | Clients verify identity bindings, signed membership, and revision history before trusting data. Keep decryption keys off the service. | The service can deny access, observe metadata, and present different histories to isolated clients. |
| Malicious member | Enforce project and environment scope on every request. Clients check author permissions at publication against signed membership history. | Authorized readers can copy plaintext. Editors can intentionally publish harmful values. Never execute dotenv content. |
| Stolen client or key | Disable compromised identities, remove them from projects, and replace exposed application credentials. | A compromised endpoint can capture plaintext and unlocked keys. |
| Compromised image | Publish signed images with digests, provenance, and a software bill of materials. Document independent verification before running the CLI. | A malicious trusted client build can read mounted files. Limit mounts to the necessary paths. |

## Implemented trust model

The [CLI identity package](../sealr-cli/internal/identity/) handles key generation, signing, private key storage and decryption. The [public protocol](../sealr-backend/protocol/identity/) handles public ID encoding, parsing and signature verification. The public ID combines the hex Ed25519 verification key and age X25519 recipient separated by a dot. The local signing seed and age identity are protected using the age scrypt recipient. Operators and owners must authenticate the full public ID independently. A new project starts with one owner. No automatic recovery authority exists.

The signing key proves authorship and does not encrypt data. The encryption key opens the project key, and the project key encrypts environment snapshots. The server stores ciphertext and key envelopes, never plaintext or the active project key.

Requests are signed over the ASCII domain `sealr/request/v1`, a newline, and Go JSON for the request with a null signature. Requests include project, actor, timestamp, a random 128-bit nonce and the proposed event if applicable. The server accepts timestamps within 60 seconds and records used nonces. Keep clocks synchronized. Use distinct identities for different instances because signatures do not bind the server origin.

Events use the separate `sealr/event/v1` domain with the same encoding rule. Fields and order are defined by [Event](../sealr-backend/protocol/projects/history.go). The SHA-256 hash of the complete signed JSON identifies the revision. The parent links the event to prior membership and file history across the project. Clients replay transitions and check a trusted checkpoint before accepting later events. A fresh device requires independent verification. A malicious service can withhold newer valid changes.

Each file uses a new age encryption to current members. Grants and removals re-encrypt all current files atomically. Previously accessible snapshots remain accessible to anyone who saved the corresponding keys and ciphertext. Future secret values may repeat prior values. Rotate actual application credentials on exposure.

The server checks authorization, signatures, scope, size and the age header. It cannot establish whether a malicious authorized writer encrypted valid data to precisely the right recipients. A malicious editor can publish unreadable content, leak plaintext or disrupt future re-encryption. Live client compromise and malicious builds are outside the protection of local encryption. Use disposable data until review.

## Browser accounts and client identity

Browser signup and login use OPAQUE. The client derives an export key that protects a portable Ed25519/X25519 private identity bundle. The browser keeps the unlocked bundle in session memory and session storage for the authenticated browser session. `sealr login EMAIL` performs the same OPAQUE exchange and imports the same identity into the CLI's separately passphrase-protected local vault. Legacy raw-password HTTP routes have been removed.

| Threat | Required behavior | Remaining exposure |
| --- | --- | --- |
| Unauthorized first signup | Show setup only while `web_users` is empty, require the deployment `SEALR_MASTER_KEY` in constant-time comparison, serialize bootstrap with an advisory lock, and close `/setup` after the first account. | The master key is a deployment secret passed in the environment; anyone who reads it before setup can create the super admin. |
| Password guessing or database disclosure | OPAQUE keeps raw passwords and export keys off the backend; use HTTPS in production. | No rate limiting or account lockout exists yet. OPAQUE registration records and account metadata remain visible in a database dump. |
| Session theft or fixation | Use at least 256 bits of randomness, store only SHA-256 token hashes, set `HttpOnly`/`SameSite=Lax` cookies, mark cookies `Secure` over HTTPS, and expire sessions after 7 days. | A browser session cookie is a bearer credential until logout or expiry; password reset, session listing, and global revoke-all are not implemented. |
| Cross-site request forgery | Pair an `HttpOnly` per-browser CSRF cookie with a hidden form token and reject POST forms without a matching constant-time token. | No `Origin`/`Referer` secondary check; the token is the control. |
| Key-access request disclosure | Restrict request submission to active project members without a current signed key grant; expose pending request metadata only to project admins. | Project membership, requester email, role and request time are visible to project admins; request records contain no secret values or key material. |
| Project and invitation leakage | Authorize every project and invitation operation by membership and role. Project admins alone can create invitations. Nonmembers receive not-found/forbidden responses without project details. Invitations are single-use and tied to the normalized invited email. | Invitation codes are bearer links stored in the database while pending. Email addresses, project names, slugs, and role membership are visible to project members and database readers. |
| Stale browser invitation acceptance | Lock the invitation row, reject already-accepted or duplicate memberships, and require the invited email to match. | There is no invitation expiry, revocation, or email delivery/verification yet. |

The master key is only a one-time bootstrap gate; it is not an encryption key. The stable `SEALR_OPAQUE_SERVER_SETUP` is required to authenticate existing accounts. Browser passwords, session tokens, export keys, and plaintext secrets must never enter logs. The browser layer does not yet write its own audit rows; extend the append-only audit design before production use.

## Browser and CLI secret flow

The browser Secrets page and session-bound signed API use the shared AES-GCM snapshot, age key-envelope, portable identity-bundle, and v2 event formats. CLI OPAQUE login unlocks the same identity and CLI snapshots use the same event format. Live PostgreSQL coverage verifies account/session-bound event persistence and plaintext exclusion. Browser role changes and removals append signed membership events. Removal re-encrypts current snapshots under a new project key and updates workspace membership in the same transaction. The isolated PostgreSQL test verifies this transition; the full Compose browser/CLI flow remains unverified. See [implementation status](secrets-implementation.md).

## Operational requirements and remaining gaps

- Access outcomes for the signed project API are recorded as actor, project, operation type, status, and time in an append-only `audit_log` table plus single-line stderr records; operator enrollment outcomes are recorded locally on stderr. Optional retention deletes access rows older than `SEALR_AUDIT_RETENTION` (minimum 24 hours). Bodies, headers containing credentials, keys, dotenv names and values, and sensitive paths never enter audit records. Browser workspace authentication and membership changes are not yet durably audited. Add restricted audit access, durable browser audit records, durable operator attribution, per-identity rate limits, owner succession, and tested recovery. Current throttling limits concurrent project requests only.
- The frontend handles OPAQUE messages, bootstrap submissions, session cookies and invitations in transit. Its container has no database mounts or storage network membership. A compromised frontend could capture user input or alter client cryptography. Internal HTTP assumes a trusted Docker network and host. Keep the API origin operator-controlled and use the configured public scheme for secure cookies and invite links. Caddy routes signed requests directly to the API in production.
- Production requires HTTPS with certificate verification through Caddy. The Caddy-free development stack publishes the frontend including proxied API routes over plain HTTP on loopback only; the CLI accepts plain HTTP only for loopback development addresses. Use synthetic data in development and never expose that listener publicly. Isolate the database and API from the development stack when running production. Use separate migration and runtime database roles, parameterized queries, bounded requests, and timeouts. Run the image as a non-root user with minimal privileges.
- Test encrypted database backups and separate client key recovery. Document procedures for lost devices, leaked credentials, compromised releases, and browser account recovery (there is no email verification, password reset, or invitation expiry yet). Verify restored history against independent checkpoints before resuming writes.

## Production release criteria

Map relevant [OWASP ASVS](https://asvs.owasp.org/) requirements to tests and review the [OWASP secrets management guidance](https://cheatsheetseries.owasp.org/cheatsheets/Secrets_Management_Cheat_Sheet.html). Record the standard version, scope, exclusions, and evidence. Require independent review of the protocol and implementation, remediation and retesting of critical and high findings, and documented disposition of remaining risks. Publish a private vulnerability reporting route and supported-version policy before release.
