// Package keyring is the public API of the keyring module, which owns the
// master key, the root key it protects and master key files (Postgres schema
// "keyring").
//
// Other modules may import only this package, never keyring/internal/...
package keyring
