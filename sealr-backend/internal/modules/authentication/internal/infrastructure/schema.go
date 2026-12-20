package authentication

import (
	"context"
	"database/sql"
	_ "embed"

	"sealr/backend/internal/platform/database"
)

//go:embed 001_init.sql
var initial string

func Migrations() []database.Migration {
	return []database.Migration{{Name: "authentication/001_init", SQL: initial}}
}

func Ready(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, "SELECT 1 FROM requests LIMIT 0")
	return err
}
