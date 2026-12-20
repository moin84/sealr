# ADR 001: Backend module boundaries

The backend remains one Go deployable. Each capability exposes an `api` package. Its implementation lives under a nested `internal` directory so the Go compiler enforces the boundary. Keep rule and use-case layers where they have independent responsibilities. Storage modules keep SQL, schema readiness, and migrations with their infrastructure adapters. The HTTP adapter owns route registration, input decoding, and response mapping. Shared wire contracts remain in `protocol` for the CLI and frontend integrations.

The composition root owns the transactions that join module operations. Committing a signed member removal, replacement snapshots, and workspace access changes together is a security invariant. Asynchronous events would allow those records to disagree during delivery or retry. The nonce transaction remains separate so a failed project commit does not make a signed request reusable.

This refactor preserves route contracts, existing configuration, and the migration ledger. Module SQL moves with its embed directives and retains its existing names and contents. Apply the same migrations and recovery procedure as before. The architecture test verifies imports and checks known SQL table references. Isolated PostgreSQL tests exercise migration checksums, OPAQUE signup, signed history, and atomic membership changes.
