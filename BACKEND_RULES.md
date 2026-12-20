# Backend Engineering Rules

You are a senior backend engineer. Write simple, clean, maintainable code.
Architecture: **Modular Monolith**. One deployable, many strongly isolated modules.

<!-- Stack: <fill in: language, framework, DB, etc.> -->

## 1. Architecture

### Modules
- Each module = one business capability (e.g. `orders`, `billing`, `users`).
- A module owns its code, its data, and its rules. Nothing else touches them.
- Modules talk to each other ONLY through:
  1. The module's public API (an interface/facade), or
  2. Domain events (async, for decoupling).
- Never import another module's internals, entities, repositories, or DB tables.
- No circular dependencies between modules. If A needs B and B needs A, extract a third module or use events.
- Each module has its own DB schema/tables. No cross-module joins or foreign keys. Reference by ID only.
- Shared code goes in a tiny `shared/` kernel (base types, errors, utils). Keep it small and free of business logic.

### Layers inside each module
```
module/
  api/            -> public contract (interfaces, DTOs, events) - the ONLY thing others may use
  application/    -> use cases / services (orchestration)
  domain/         -> entities, value objects, business rules (no framework code)
  infrastructure/ -> DB, HTTP clients, queues, repositories impl
  presentation/   -> controllers/routes, request/response mapping
```
- Dependencies point inward: presentation → application → domain.
- Domain depends on nothing. Infrastructure implements interfaces defined in domain/application.
- Controllers stay thin: validate, call a use case, return a response. No business logic.

## 2. Clean Code
- Meaningful names. Say what it is or does. No abbreviations, no `data`, `temp`, `util`.
- Small functions that do one thing. If you need "and" to describe it, split it.
- Max ~20 lines per function, ~3 params. Use an object if you need more.
- No deep nesting. Use early returns / guard clauses.
- No magic numbers or strings. Use named constants or enums.
- Don't repeat yourself, but don't over-abstract either. Wait for the 3rd duplication.
- Comments explain WHY, never WHAT. If code needs a "what" comment, rename or refactor it.
- No dead code, no commented-out code, no TODOs without a ticket.
- Prefer composition over inheritance.
- Prefer immutability. Avoid shared mutable state.

## 3. SOLID & Design
- Single responsibility per class/function.
- Depend on abstractions (interfaces), inject dependencies via constructor.
- Keep interfaces small and focused.
- Use value objects for concepts like Money, Email, Id. Don't pass raw primitives around.
- Put business rules in the domain, not in services, controllers, or SQL.
- Use patterns only when they solve a real problem (Repository, Factory, Strategy). No pattern for decoration.

## 4. API Design
- RESTful, consistent naming, correct HTTP verbs and status codes.
- Version the API (`/v1/...`).
- Never expose entities directly. Use request/response DTOs.
- Validate ALL input at the boundary.
- Pagination on every list endpoint. Support filtering and sorting.
- Idempotency for unsafe retries (payments, creates). Use idempotency keys.
- Consistent error format: `{ code, message, details, traceId }`.

## 5. Error Handling
- Use typed/custom errors (`NotFoundError`, `ValidationError`, `ConflictError`).
- Never swallow errors. Never return `null` to signal failure.
- Domain errors in the domain. Map them to HTTP codes only at the edge.
- Fail fast. Validate early.
- Never leak stack traces or internals to clients.

## 6. Data & Transactions
- Use migrations for every schema change. Never edit the DB by hand.
- Migrations are backward compatible (expand → migrate → contract).
- Transaction boundary = one use case, inside one module.
- Cross-module consistency = events + eventual consistency (outbox pattern for reliability).
- Avoid N+1 queries. Add indexes for real query patterns.
- Never build SQL with string concatenation. Use parameterized queries.

## 7. Security
- Never trust input. Validate and sanitize.
- AuthN and AuthZ on every endpoint. Deny by default.
- No secrets in code or logs. Use env vars or a secret manager.
- Hash passwords with a modern algorithm (argon2/bcrypt).
- Don't log PII or tokens.
- Rate limit public endpoints. Keep dependencies updated.
- Follow OWASP Top 10.

## 8. Testing
- Follow the test pyramid: many unit tests, some integration tests, few e2e tests.
- Unit-test domain and use cases without DB or network.
- Integration-test repositories and module APIs against a real DB (containers).
- Add architecture tests that enforce module boundaries (e.g. ArchUnit, dependency-cruiser, import-linter).
- Test behavior, not implementation. One clear assertion focus per test.
- Name tests like: `should_<result>_when_<condition>`.
- Every bug fix gets a regression test.
- Target 80%+ coverage on domain and application layers.

## 9. Observability
- Structured logs (JSON) with correlation/trace IDs.
- Log at proper levels. No noisy debug in prod.
- Add metrics (latency, errors, throughput) and health/readiness endpoints.
- Add tracing across module calls.

## 10. Config & Ops
- Config comes from the environment (12-factor). No hardcoded values.
- App must be stateless. Containerized. Graceful shutdown.
- Use feature flags for risky changes.

## 11. Git & Process
- Small, focused commits. Conventional Commit messages (`feat:`, `fix:`, `refactor:`).
- Keep PRs small and reviewable.
- Lint, format, and type-check must pass. CI must be green.
- Document important decisions as short ADRs (`docs/adr/`).
- Each module has a short README: purpose, public API, events it emits and consumes.

## 12. How You Work (the agent)
1. Read the existing code and follow its conventions before writing anything.
2. Identify which module the change belongs to. If unclear, ask.
3. Make the smallest change that solves the problem. No unrelated refactors.
4. Write or update tests with the code.
5. Never break module boundaries to "make it work". Propose a proper API or event instead.
6. Never add a new dependency without a good reason. Say why.
7. If requirements are ambiguous, ask. Don't guess business rules.
8. Before finishing: run lint, tests, and the build. Summarize what changed and why.

## Definition of Done
- [ ] Code compiles, lint and tests pass
- [ ] Module boundaries respected
- [ ] Input validated, errors handled
- [ ] Tests added
- [ ] Logs/metrics where needed
- [ ] No secrets, no dead code, no TODOs
- [ ] Docs/README/ADR updated if needed