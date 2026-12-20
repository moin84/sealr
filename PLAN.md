# Sealr implementation plan

The first development build provides a Go modular monolith, a browser frontend, a developer CLI and a Docker deployment. The [repository layout](AGENTS.md#required-repository-layout) applies to every implementation. Ship tests and feature documentation with each change.

## Delivery status

| Area | Implemented | Remaining work |
| --- | --- | --- |
| Foundation | [Separate backend, frontend, and CLI services](README.md#repository), PostgreSQL, development and Caddy production Compose stacks, [module-owned migrations](docs/backend.md#schema-evolution), and a production publish pipeline with versioned tags, optional multi-platform builds, and attestations | Registry/receipt signing, digest-pinned deployment drills, and distribution rehearsals |
| Access | Operator-approved public IDs, signed requests, owner, editor and reader roles | Owner succession, durable operator attribution and abuse controls |
| Sharing | Browser and CLI OPAQUE identity, v2 signed events, client-encrypted snapshots, key grants, signed role transitions, key-rotating member removal, history, and restore; see [implementation status](docs/secrets-implementation.md) | Full Compose verification, independent review and recovery drills |
| Browser workspace | [One-time master-key super-admin setup](docs/frontend.md), OPAQUE signup/login/sessions/logout, super admin project listing, creation with an initial admin invitation, and rename, plus admin/editor/viewer memberships, invitation links, member key-access requests, and client-encrypted snapshots | Password reset, invitation expiry, rate limits, browser audit records, and atomic cryptographic membership changes |
| Developer tools | [CLI](docs/cli.md) key-level and whole-file operations, diff, push, pull, verified history and selective rollback | Additional filesystem failure tests, broader dotenv compatibility, and multiple files per environment |
| Frontend | [Browser workspace and Secrets UI](docs/frontend.md) with session-bound v2 signed history, environment snapshots, key grants, history, restore, and key/value rows | Browser role/removal actions must update signed history and rotate keys atomically; key recovery and project-key recovery flows remain |
| Operations | [Deployment guide](docs/deployment.md), [production image/CLI guide](docs/production.md), readiness checks, persistent append-only audit with retention, and local verification | Verify restore and upgrade procedures, harden database transport, and rehearse publishing/rollback to a real registry |

## Concept mapping

[Concepts from the previous prototype](docs/concepts.md) records which product, security, workflow, and interface ideas were kept, adapted, deferred, or replaced. Browser workspace onboarding follows [CONCEPTS.md](CONCEPTS.md) while secret snapshots remain client-encrypted in the CLI protocol.

## Design decisions

- Use portable Ed25519 and age identities for the browser and CLI. Authenticate browser and CLI accounts with OPAQUE; use hashed opaque sessions, CSRF tokens, and `HttpOnly` cookies for the browser.
- Gate the first browser super-admin signup with the deployment environment master key and close setup after the first account. The key does not encrypt data. The development stack uses a documented synthetic default; production leaves it unset until configured.
- Keep browser accounts and invitations scoped by project membership and roles (`admin`, `editor`, `viewer`). Approval is not yet required for existing accounts joining through a matching-email invitation link.
- Encrypt environment snapshots locally with one project key wrapped to each active member. The service stores signed ciphertext and member envelopes, never plaintext or the active key.
- The browser and CLI use the same v2 signed event and project-key formats. Browser role changes append signed events; member removal rotates the project key and updates workspace access atomically.
- A numbered transition migration deletes legacy user/project/event data once, as requested, while preserving the migration ledger. See [upgrade and recovery](docs/secrets-implementation.md#upgrade-and-recovery).
- Project roles span development, staging and production. Use separate projects for separate access boundaries.

## Release gate

The browser-to-CLI secret path is partially implemented. Complete the membership transition work, run the disposable Compose integration flow, complete the [test matrix](docs/testing.md), review the [threat model](docs/security.md), and obtain independent security review before production use. No production release has been published.
