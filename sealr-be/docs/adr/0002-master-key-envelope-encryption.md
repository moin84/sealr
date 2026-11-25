# 0002. Master key is never stored; envelope encryption

- Status: accepted
- Date: 2026-11-25

## Context

The original requirement was to put a master key in a file at deploy time, store it in the database, then delete the file. But anyone who obtains a database dump would then also hold the key that decrypts every secret in it, so storing the key makes encryption at rest pointless.

## Decision

- **The operator generates a 256-bit master key** (`sealr keygen`) and keeps it offline.
- **On initialisation, Sealr generates a random root key** and wraps it with AES-256-GCM under a key derived from the master key (HKDF-SHA256 with a random salt).
- **Only the salt and the wrapped root key are stored** (`keyring.root_key`). The master key is not.
- **Changing the super admin requires the master key.** Verification is done by unwrapping the root key.
- **The key file is overwritten and deleted** after a successful run, as originally required.

## Consequences

- **Safer:** a database dump alone reveals no secrets.
- **Safer:** rotating the master key re-wraps one value instead of re-encrypting every secret.
- **Operator duty:** the master key must be backed up and cannot be recovered. The CLI asks for confirmation before deleting the key file.
- **Future work:** the server will need the master key at startup to unseal. That will be designed when the server exists.
