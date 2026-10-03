-- name: IsInitialized :one
SELECT EXISTS (SELECT 1 FROM organization);

-- name: CreateOrganization :exec
INSERT INTO organization (id, name) VALUES (1, $1);

-- name: GetOrganization :one
SELECT * FROM organization WHERE id = 1;

-- name: CreateUser :one
INSERT INTO users (id, email, name, password_hash, is_super_admin)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE lower(email) = lower(sqlc.arg(email));

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: ListUsers :many
SELECT * FROM users ORDER BY lower(name), created_at;

-- name: SetLoginFailures :exec
UPDATE users SET failed_logins = $2, locked_until = $3 WHERE id = $1;

-- name: UpdateUserName :one
UPDATE users SET name = $2 WHERE id = $1 RETURNING *;

-- name: UpdateUserEmail :one
UPDATE users SET email = $2 WHERE id = $1 RETURNING *;

-- name: UpdateUserPassword :exec
UPDATE users SET password_hash = $2, failed_logins = 0, locked_until = NULL WHERE id = $1;

-- name: CreateSession :exec
INSERT INTO sessions (id, user_id, token_hash, kind, ip, user_agent, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetSessionByTokenHash :one
SELECT sqlc.embed(sessions), sqlc.embed(users)
FROM sessions
JOIN users ON users.id = sessions.user_id
WHERE sessions.token_hash = $1 AND sessions.expires_at > now();

-- name: TouchSession :exec
UPDATE sessions SET last_used_at = now(), expires_at = $2 WHERE id = $1;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE id = $1;

-- name: DeleteOtherSessions :execrows
DELETE FROM sessions WHERE user_id = $1 AND id <> $2;

-- name: DeleteExpiredSessions :execrows
DELETE FROM sessions WHERE expires_at <= now();

-- name: InsertAudit :exec
INSERT INTO audit_log (actor_id, action, target, ip) VALUES ($1, $2, $3, $4);

-- name: ListAudit :many
SELECT a.id, a.actor_id, a.action, a.target, a.ip, a.created_at, u.name AS actor_name
FROM audit_log a
LEFT JOIN users u ON u.id = a.actor_id
ORDER BY a.id DESC
LIMIT $1;

-- name: DeleteAuditBefore :execrows
DELETE FROM audit_log WHERE created_at < $1;
