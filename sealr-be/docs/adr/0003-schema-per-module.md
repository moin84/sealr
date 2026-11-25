# 0003. One Postgres schema per module

- Status: accepted
- Date: 2026-11-25

## Context

In a modular monolith, a shared `public` schema lets modules couple through joins and foreign keys, which defeats the module boundaries.

## Decision

- **Each module owns a Postgres schema named after it** (`audit`, `keyring`, `identity`) and creates it in its first migration.
- **Migrations are embedded per module.** `public.schema_migrations` tracks them by `(module, version)`, and they are applied in one transaction under an advisory lock.
- **No cross-schema joins or foreign keys.** Modules reference each other's data by ID and read it through public APIs.

## Consequences

- **Clear ownership:** each table belongs to exactly one module, and extracting a module means moving its schema.
- **Harder reporting:** queries that span modules have to go through module APIs, not SQL joins.
- **Future option:** separate database roles per schema become possible, to restrict each module's privileges.
