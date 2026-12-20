package revisions

import (
	"context"
	"database/sql"
	_ "embed"

	"sealr/backend/internal/platform/database"
)

//go:embed 001_init.sql
var initial string

func Migrations() []database.Migration {
	return []database.Migration{{Name: "revisions/001_init", SQL: initial}}
}

func Ready(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, "SELECT 1 FROM events LIMIT 0")
	return err
}
