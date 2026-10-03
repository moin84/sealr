-- name: CreateInvitation :one
INSERT INTO invitations (id, email, code_hash, invited_by, expires_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: AddInvitationGrant :exec
INSERT INTO invitation_grants (invitation_id, project_id, role) VALUES ($1, $2, $3);

-- name: GetPendingInvitationByCodeHash :one
SELECT * FROM invitations
WHERE code_hash = $1 AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at > now();

-- name: LockPendingInvitationByCodeHash :one
SELECT * FROM invitations
WHERE code_hash = $1 AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at > now()
FOR UPDATE;

-- name: GetInvitationByID :one
SELECT * FROM invitations WHERE id = $1;

-- name: ListPendingInvitations :many
SELECT i.*, u.name AS inviter_name
FROM invitations i
JOIN users u ON u.id = i.invited_by
WHERE i.accepted_at IS NULL AND i.revoked_at IS NULL AND i.expires_at > now()
ORDER BY i.created_at DESC;

-- name: ListGrantsForInvitations :many
SELECT g.invitation_id, g.project_id, g.role, p.slug, p.name
FROM invitation_grants g
JOIN projects p ON p.id = g.project_id
WHERE g.invitation_id = ANY (sqlc.arg(ids)::uuid[])
ORDER BY lower(p.name);

-- name: RevokeInvitation :exec
UPDATE invitations SET revoked_at = now() WHERE id = $1 AND accepted_at IS NULL;

-- name: MarkInvitationAccepted :exec
UPDATE invitations SET accepted_at = now(), accepted_user_id = $2 WHERE id = $1;
