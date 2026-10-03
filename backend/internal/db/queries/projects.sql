-- name: CreateProject :one
INSERT INTO projects (id, name, slug, dek_wrapped, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetProjectBySlug :one
SELECT * FROM projects WHERE slug = $1;

-- name: GetProjectByID :one
SELECT * FROM projects WHERE id = $1;

-- name: SlugExists :one
SELECT EXISTS (SELECT 1 FROM projects WHERE slug = $1);

-- name: ListAllProjects :many
SELECT * FROM projects ORDER BY lower(name);

-- name: ListProjectsForUser :many
SELECT sqlc.embed(p), m.role
FROM projects p
JOIN project_members m ON m.project_id = p.id
WHERE m.user_id = $1
ORDER BY lower(p.name);

-- name: ListProjectKeys :many
SELECT id, dek_wrapped FROM projects ORDER BY id;

-- name: UpdateProjectDEK :exec
UPDATE projects SET dek_wrapped = $2 WHERE id = $1;

-- name: GetMemberRole :one
SELECT role FROM project_members WHERE project_id = $1 AND user_id = $2;

-- name: IsAnyProjectAdmin :one
SELECT EXISTS (SELECT 1 FROM project_members WHERE user_id = $1 AND role = 'admin');

-- name: InsertMember :exec
INSERT INTO project_members (project_id, user_id, role, added_by)
VALUES ($1, $2, $3, $4);

-- name: UpsertMember :exec
INSERT INTO project_members (project_id, user_id, role, added_by)
VALUES ($1, $2, $3, $4)
ON CONFLICT (project_id, user_id) DO UPDATE SET role = EXCLUDED.role;

-- name: GetMember :one
SELECT sqlc.embed(u), m.role, m.added_at
FROM project_members m
JOIN users u ON u.id = m.user_id
WHERE m.project_id = $1 AND m.user_id = $2;

-- name: ListMembers :many
SELECT sqlc.embed(u), m.role, m.added_at
FROM project_members m
JOIN users u ON u.id = m.user_id
WHERE m.project_id = $1
ORDER BY lower(u.name);

-- name: UpdateMemberRole :exec
UPDATE project_members SET role = $3 WHERE project_id = $1 AND user_id = $2;

-- name: RemoveMember :exec
DELETE FROM project_members WHERE project_id = $1 AND user_id = $2;

-- name: LockProjectAdmins :many
-- Locks the project's admin rows so "last admin" checks are race-free.
SELECT user_id FROM project_members
WHERE project_id = $1 AND role = 'admin'
FOR UPDATE;
