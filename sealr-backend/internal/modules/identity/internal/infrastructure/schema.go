package identity

import (
	"context"
	"database/sql"
	_ "embed"

	"sealr/backend/internal/platform/database"
)

//go:embed 001_init.sql
var initial string

//go:embed 002_enrollment_write.sql
var enrollmentWrite string

func Migrations() []database.Migration {
	return []database.Migration{
		{Name: "identity/001_init", SQL: initial},
		{Name: "identity/002_enrollment_write", SQL: enrollmentWrite},
	}
}

func Ready(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, "SELECT 1 FROM principals LIMIT 0")
	return err
}
