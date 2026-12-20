// Package accounts owns browser account credentials and sessions.
package accounts

import (
	"context"
	"database/sql"
	_ "embed"

	"sealr/backend/internal/platform/database"
)

//go:embed 001_init.sql
var initial string

//go:embed 002_opaque_identity.sql
var opaqueIdentity string

func Migrations() []database.Migration {
	return []database.Migration{{Name: "accounts/001_init", SQL: initial}, {Name: "accounts/002_opaque_identity", SQL: opaqueIdentity}}
}

func Ready(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, "SELECT 1 FROM web_users LIMIT 0"); err != nil {
		return err
	}
	_, err := db.ExecContext(ctx, "SELECT 1 FROM web_sessions LIMIT 0")
	return err
}
