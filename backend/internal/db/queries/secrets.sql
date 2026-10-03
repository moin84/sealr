-- name: CreateFolder :one
INSERT INTO folders (id, project_id, name) VALUES ($1, $2, $3) RETURNING *;

-- name: GetFolder :one
SELECT * FROM folders WHERE project_id = $1 AND name = $2;

-- name: ListFolders :many
SELECT * FROM folders WHERE project_id = $1 ORDER BY lower(name);

-- name: DeleteFolder :exec
DELETE FROM folders WHERE id = $1;

-- name: CreateFile :one
INSERT INTO env_files (id, folder_id, name) VALUES ($1, $2, $3) RETURNING *;

-- name: GetFile :one
SELECT * FROM env_files WHERE folder_id = $1 AND name = $2;

-- name: ListFilesForProject :many
SELECT f.*, (SELECT count(*) FROM secrets_current s WHERE s.env_file_id = f.id)::int AS secret_count
FROM env_files f
JOIN folders d ON d.id = f.folder_id
WHERE d.project_id = $1
ORDER BY lower(f.name);

-- name: DeleteFile :exec
DELETE FROM env_files WHERE id = $1;

-- name: LockFileHead :one
SELECT head_commit_id FROM env_files WHERE id = $1 FOR UPDATE;

-- name: SetFileHead :exec
UPDATE env_files SET head_commit_id = $2 WHERE id = $1;

-- name: InsertCommit :one
INSERT INTO commits (id, env_file_id, parent_id, author_id, message, revert_of, created_at, hash)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING seq;

-- name: InsertCommitEntry :exec
INSERT INTO commit_entries (commit_id, key, op, value_sealed) VALUES ($1, $2, $3, $4);

-- name: UpsertCurrentSecret :exec
INSERT INTO secrets_current (env_file_id, key, commit_id) VALUES ($1, $2, $3)
ON CONFLICT (env_file_id, key) DO UPDATE SET commit_id = EXCLUDED.commit_id;

-- name: DeleteCurrentSecret :exec
DELETE FROM secrets_current WHERE env_file_id = $1 AND key = $2;

-- name: ListCurrentSecrets :many
SELECT s.key, e.value_sealed, c.id AS commit_id, c.created_at, u.id AS author_id, u.name AS author_name
FROM secrets_current s
JOIN commit_entries e ON e.commit_id = s.commit_id AND e.key = s.key
JOIN commits c ON c.id = s.commit_id
JOIN users u ON u.id = c.author_id
WHERE s.env_file_id = $1
ORDER BY s.key;

-- name: ListCommits :many
SELECT c.id, c.seq, c.parent_id, c.message, c.revert_of, c.created_at, c.hash, u.id AS author_id, u.name AS author_name
FROM commits c
JOIN users u ON u.id = c.author_id
WHERE c.env_file_id = $1
ORDER BY c.seq DESC
LIMIT $2;

-- name: ListEntryOpsForCommits :many
SELECT commit_id, key, op FROM commit_entries
WHERE commit_id = ANY (sqlc.arg(ids)::uuid[])
ORDER BY key;

-- name: GetCommit :one
SELECT c.id, c.seq, c.parent_id, c.message, c.revert_of, c.created_at, c.hash, u.id AS author_id, u.name AS author_name
FROM commits c
JOIN users u ON u.id = c.author_id
WHERE c.id = $1 AND c.env_file_id = $2;

-- name: ListCommitEntries :many
SELECT key, op, value_sealed FROM commit_entries WHERE commit_id = $1 ORDER BY key;

-- name: GetPreviousEntry :one
-- The most recent change to a key strictly before the given commit.
SELECT e.commit_id, e.op, e.value_sealed
FROM commit_entries e
JOIN commits c ON c.id = e.commit_id
WHERE c.env_file_id = $1 AND e.key = $2 AND c.seq < $3
ORDER BY c.seq DESC
LIMIT 1;

-- name: ListKeyHistory :many
SELECT e.op, e.value_sealed, c.id AS commit_id, c.message, c.created_at, u.id AS author_id, u.name AS author_name
FROM commit_entries e
JOIN commits c ON c.id = e.commit_id
JOIN users u ON u.id = c.author_id
WHERE c.env_file_id = $1 AND e.key = $2
ORDER BY c.seq DESC
LIMIT 200;

-- name: ListCommitsForVerify :many
SELECT id, parent_id, author_id, message, revert_of, created_at, hash
FROM commits
WHERE env_file_id = $1
ORDER BY seq ASC;

-- name: ListEntriesForVerify :many
SELECT e.commit_id, e.key, e.op, e.value_sealed
FROM commit_entries e
JOIN commits c ON c.id = e.commit_id
WHERE c.env_file_id = $1
ORDER BY c.seq ASC, e.key ASC;
