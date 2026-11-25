# Security model

## Key hierarchy

```
master key (operator-held, 256-bit, never stored)
  └─ HKDF-SHA256(master key, random salt, "sealr:kek:v1") → key-encryption key
       └─ AES-256-GCM wraps a random 256-bit root key → keyring.root_key
```

- **The master key is never written to the database** ([ADR 0002](adr/0002-master-key-envelope-encryption.md)). The database holds only the salt and the wrapped root key.
- **A wrong or tampered key is rejected by GCM authentication.** Verifying the master key works by unwrapping the root key.
- **Rotating the master key will only re-wrap one value**, because future secrets are encrypted with keys derived from the root key.
- **The master key can't leak through formatting:** `MasterKey` prints as `REDACTED`, and key bytes are zeroed after use.

**Losing the master key is unrecoverable.** Back it up before running `superadmin`, which deletes the key file.

## Super admin

- **Creating** the super admin initialises the keyring from the master key.
- **Updating** it requires the master key, so shell and database access alone cannot take over the account.
- **Passwords** are hashed with Argon2id (64 MiB, t=3, p=4) in PHC format. The policy is at least 12 characters, valid UTF-8, and at most 1024 bytes. A new password must differ from the current one.
- **At most one super admin** can exist, which a partial unique index enforces.
- **Passwords are never accepted as flags.** Use the hidden prompt or `--password-stdin`.

## Audit log

- **Every change writes an `audit.events` row** in the same transaction as the change, recording the actor, the action and the fields that changed. Secrets are never recorded.
- **A database trigger** blocks UPDATE, DELETE and TRUNCATE on the table.

## Key files

- **`keygen` writes with mode 0600** and refuses to overwrite an existing file. Reading warns if the file is accessible to other users.
- **After a successful run the file is overwritten with zeros, synced and deleted.** On copy-on-write filesystems (btrfs, ZFS) and SSDs the overwrite is best effort, so keep `bootstrap/` on tmpfs where possible.
- **Read-only secret mounts can't be deleted.** The command warns you to remove the secret yourself.

## Runtime

- **Production image:** a static binary on `distroless/static:nonroot`, with no shell. Compose runs it with a read-only filesystem, all capabilities dropped and `no-new-privileges`.
- **Production network:** Postgres is not published, and the backend network is internal.
- **Production TLS:** without an explicit setting, `SEALR_DB_SSLMODE` defaults to `require`.
- **Connection errors never print the database password**, including errors from parsing the URL.
- **Ctrl-C** restores terminal echo. An interrupted run leaves nothing half-written, because each change is a single transaction.
