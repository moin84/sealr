// Package domain defines the key hierarchy:
//
//	master key (32 random bytes, held by the operator, never stored)
//	  └─ HKDF-SHA256(master key, salt, "sealr:kek:v1") = key-encryption key
//	       └─ AES-256-GCM wraps the root key (32 random bytes)
//
// Only the salt and the wrapped root key are persisted. Future data keys
// derive from the root key, so rotating the master key means re-wrapping one
// value rather than re-encrypting every secret.
package domain
