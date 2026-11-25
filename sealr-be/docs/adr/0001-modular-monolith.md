# 0001. Modular monolith

- Status: accepted
- Date: 2026-11-25

## Context

Sealr will grow from super-admin bootstrap into secrets, environments, version history with rollback, RBAC, an HTTP API, a frontend and a separate CLI. It is self-hosted and shipped as a single Docker image, so operational simplicity matters. Microservices would add network hops, distributed transactions and deployment complexity that a self-hosted secret manager cannot justify.

## Decision

Build one binary, structured as a modular monolith:

- **Business modules:** `internal/modules/<name>`, each with `domain`, `application`, `infrastructure` and `transport` layers.
- **Boundaries:** modules interact only through a public package (`api.go`). Go's `internal/` rule makes crossing a boundary a compile error.
- **Wiring:** a single composition root (`internal/app`) wires modules together.
- **Shared code:** technical concerns live in `internal/platform` and stay module-agnostic.
- **Enforcement:** `internal/architecture` tests check dependency and layout rules on every `go test`.

## Consequences

- **Easier:** one deployable and one database, and use cases can write across modules atomically with a single transaction.
- **Easier:** a module can be extracted into a service later by putting a network transport in front of its existing API.
- **Harder:** more files and folders than a flat layout, and contributors must learn where code belongs. `docs/architecture.md` explains this.
