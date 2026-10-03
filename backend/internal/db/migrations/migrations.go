// Package migrations embeds the SQL schema migrations. They are only applied
// by the explicit `sealr-server migrate` command, never on server start.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
