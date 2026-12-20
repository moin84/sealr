# Workspace module

Owns browser project metadata, project membership, role changes, invitations, project-key access requests, and archived workspace state in `web_projects`, `web_members`, `web_invitations`, and `web_key_requests`.

The [module API](api/api.go) exposes project summaries, invitations, memberships, and access requests. A new project is created with metadata only (no membership or invitation) through one transaction-bound operation. Super admins can invite project members and view the full admin roster; project admins can invite members. Archiving hides a project from lists and direct access. Project name and slug rules live in [domain](internal/domain). SQL and migrations live in [infrastructure](internal/infrastructure). It depends only on `protocol/web`; it does not read account tables. The application composition root coordinates account lookups and filters super-admins from member counts and lists. Pending key requests are account/project metadata; the composition root verifies the current signed key-grant state before a request is stored and resolves a request in the same transaction as a grant event.

Archived projects retain their project, membership, and invitation rows. The module excludes them from project and invitation lookups, which revokes browser access without deleting records. `workspace/002_archive` adds the nullable `archived_at` column. `workspace/003_secret_access_requests` adds the pending key-request table; grant resolution and member removal update it transactionally. Migration rollback is not automated. Recovery from an accidental archive currently requires a database backup because there is no unarchive operation.

The module does not publish or subscribe to asynchronous events.
