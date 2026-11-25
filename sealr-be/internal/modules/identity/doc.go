// Package identity is the public API of the identity module, which owns
// users, the super admin and password handling (Postgres schema "identity").
//
// It exposes no API to other modules yet; only wiring and commands.
// Other modules must not import identity/internal/...
package identity
