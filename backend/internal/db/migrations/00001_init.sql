-- +goose Up

-- Exactly one organization per instance. Its existence marks the instance as initialized.
CREATE TABLE organization (
    id         smallint    PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    name       text        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE users (
    id             uuid        PRIMARY KEY,
    email          text        NOT NULL,
    name           text        NOT NULL,
    password_hash  text        NOT NULL,
    is_super_admin boolean     NOT NULL DEFAULT false,
    failed_logins  integer     NOT NULL DEFAULT 0,
    locked_until   timestamptz,
    created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_email_key ON users (lower(email));
-- At most one super admin can ever exist.
CREATE UNIQUE INDEX users_single_super_admin ON users (is_super_admin) WHERE is_super_admin;

CREATE TABLE sessions (
    id           uuid        PRIMARY KEY,
    user_id      uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash   bytea       NOT NULL UNIQUE,
    kind         text        NOT NULL CHECK (kind IN ('web', 'cli')),
    ip           text,
    user_agent   text,
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz NOT NULL DEFAULT now(),
    expires_at   timestamptz NOT NULL
);
CREATE INDEX sessions_user_id_idx ON sessions (user_id);

CREATE TABLE projects (
    id          uuid        PRIMARY KEY,
    name        text        NOT NULL,
    slug        text        NOT NULL UNIQUE,
    -- Per-project data encryption key, wrapped (AES-256-GCM) with the instance master key.
    dek_wrapped bytea       NOT NULL,
    created_by  uuid        NOT NULL REFERENCES users (id),
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE project_members (
    project_id uuid        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role       text        NOT NULL CHECK (role IN ('admin', 'editor', 'viewer')),
    added_by   uuid        REFERENCES users (id) ON DELETE SET NULL,
    added_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (project_id, user_id)
);
CREATE INDEX project_members_user_id_idx ON project_members (user_id);

CREATE TABLE invitations (
    id               uuid        PRIMARY KEY,
    email            text        NOT NULL,
    -- SHA-256 of the invitation code; the code itself is never stored.
    code_hash        bytea       NOT NULL UNIQUE,
    invited_by       uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at       timestamptz NOT NULL DEFAULT now(),
    expires_at       timestamptz NOT NULL,
    accepted_at      timestamptz,
    accepted_user_id uuid        REFERENCES users (id) ON DELETE SET NULL,
    revoked_at       timestamptz
);

-- One invitation can grant roles on many projects at once.
CREATE TABLE invitation_grants (
    invitation_id uuid NOT NULL REFERENCES invitations (id) ON DELETE CASCADE,
    project_id    uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    role          text NOT NULL CHECK (role IN ('admin', 'editor', 'viewer')),
    PRIMARY KEY (invitation_id, project_id)
);

CREATE TABLE folders (
    id         uuid        PRIMARY KEY,
    project_id uuid        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    name       text        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (project_id, name)
);

CREATE TABLE env_files (
    id             uuid        PRIMARY KEY,
    folder_id      uuid        NOT NULL REFERENCES folders (id) ON DELETE CASCADE,
    name           text        NOT NULL,
    head_commit_id uuid,
    created_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (folder_id, name)
);

-- Git-like, append-only history. Every change to a file is one commit.
CREATE TABLE commits (
    id          uuid        PRIMARY KEY,
    seq         bigserial   NOT NULL UNIQUE,
    env_file_id uuid        NOT NULL REFERENCES env_files (id) ON DELETE CASCADE,
    parent_id   uuid        REFERENCES commits (id),
    author_id   uuid        NOT NULL REFERENCES users (id),
    message     text        NOT NULL,
    revert_of   uuid        REFERENCES commits (id),
    created_at  timestamptz NOT NULL,
    -- SHA-256 over the parent hash and this commit's content; forms a tamper-evident chain.
    hash        text        NOT NULL
);
CREATE INDEX commits_env_file_seq_idx ON commits (env_file_id, seq DESC);

ALTER TABLE env_files
    ADD CONSTRAINT env_files_head_commit_fk FOREIGN KEY (head_commit_id) REFERENCES commits (id);

CREATE TABLE commit_entries (
    commit_id    uuid  NOT NULL REFERENCES commits (id) ON DELETE CASCADE,
    key          text  NOT NULL,
    op           text  NOT NULL CHECK (op IN ('set', 'delete')),
    -- AES-256-GCM sealed value (NULL for deletes).
    value_sealed bytea,
    PRIMARY KEY (commit_id, key),
    CHECK ((op = 'set') = (value_sealed IS NOT NULL))
);
CREATE INDEX commit_entries_key_idx ON commit_entries (key);

-- Materialized head: which commit holds the current value of each key.
CREATE TABLE secrets_current (
    env_file_id uuid NOT NULL REFERENCES env_files (id) ON DELETE CASCADE,
    key         text NOT NULL,
    commit_id   uuid NOT NULL REFERENCES commits (id) ON DELETE CASCADE,
    PRIMARY KEY (env_file_id, key)
);

CREATE TABLE audit_log (
    id         bigserial   PRIMARY KEY,
    actor_id   uuid        REFERENCES users (id) ON DELETE SET NULL,
    action     text        NOT NULL,
    target     text        NOT NULL,
    ip         text,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_log_created_at_idx ON audit_log (created_at DESC);

-- History rows are immutable: block updates on commits, entries and the audit log.
-- (Deletes are allowed so that deleting a file or folder can cascade.)
-- +goose StatementBegin
CREATE FUNCTION sealr_forbid_update() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION '% is append-only', TG_TABLE_NAME;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER commits_no_update BEFORE UPDATE ON commits
    FOR EACH ROW EXECUTE FUNCTION sealr_forbid_update();
CREATE TRIGGER commit_entries_no_update BEFORE UPDATE ON commit_entries
    FOR EACH ROW EXECUTE FUNCTION sealr_forbid_update();
CREATE TRIGGER audit_log_no_update BEFORE UPDATE ON audit_log
    FOR EACH ROW EXECUTE FUNCTION sealr_forbid_update();

-- +goose Down
DROP TABLE audit_log;
DROP TABLE secrets_current;
DROP TABLE commit_entries;
ALTER TABLE env_files DROP CONSTRAINT env_files_head_commit_fk;
DROP TABLE commits;
DROP TABLE env_files;
DROP TABLE folders;
DROP TABLE invitation_grants;
DROP TABLE invitations;
DROP TABLE project_members;
DROP TABLE projects;
DROP TABLE sessions;
DROP TABLE users;
DROP TABLE organization;
DROP FUNCTION sealr_forbid_update();
