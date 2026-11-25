CREATE SCHEMA IF NOT EXISTS identity;

CREATE TABLE identity.users (
    id             uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    email          text        NOT NULL,
    password_hash  text        NOT NULL,
    is_super_admin boolean     NOT NULL DEFAULT false,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX users_email_key ON identity.users (lower(email));

-- At most one super admin can exist.
CREATE UNIQUE INDEX users_single_super_admin ON identity.users (is_super_admin) WHERE is_super_admin;
