CREATE SCHEMA IF NOT EXISTS keyring;

-- Singleton row. The master key itself is never stored: only the KDF salt and
-- the root key wrapped (AES-256-GCM) by a key derived from the master key.
CREATE TABLE keyring.root_key (
    id               smallint    PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    version          integer     NOT NULL,
    kdf              text        NOT NULL,
    kdf_salt         bytea       NOT NULL,
    wrapped_root_key bytea       NOT NULL,
    created_at       timestamptz NOT NULL DEFAULT now(),
    rotated_at       timestamptz
);
