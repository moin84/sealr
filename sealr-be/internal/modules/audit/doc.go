// Package audit is the public API of the audit module, which owns the
// append-only event log (Postgres schema "audit").
//
// Other modules may import only this package, never audit/internal/...
package audit
