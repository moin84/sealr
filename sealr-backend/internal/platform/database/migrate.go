package database

import (
	"context"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
)

//go:embed 001_opaque_identity_reset.sql
var opaqueIdentityResetSQL string

// TransitionMigration drops all old account and project data exactly once.
// The migration record is preserved so normal startup never repeats the reset.
func TransitionMigration() Migration {
	return Migration{Name: "transition/001_opaque_identity_reset", SQL: opaqueIdentityResetSQL}
}

type Migration struct {
	Name string
	SQL  string
}

// Migrate serializes concurrent installers and commits all pending steps together.
func Migrate(ctx context.Context, db *sql.DB, steps ...Migration) error {
	return Within(ctx, db, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(7365616,1)"); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS sealr_migrations (
   name text PRIMARY KEY, checksum text NOT NULL, applied_at timestamptz NOT NULL DEFAULT now()
  )`); err != nil {
			return err
		}
		for _, step := range steps {
			checksum := fmt.Sprintf("%x", sha256.Sum256([]byte(step.SQL)))
			var existing string
			err := tx.QueryRowContext(ctx, "SELECT checksum FROM sealr_migrations WHERE name=$1", step.Name).Scan(&existing)
			switch {
			case errors.Is(err, sql.ErrNoRows):
				if _, err = tx.ExecContext(ctx, step.SQL); err != nil {
					return fmt.Errorf("apply %s: %w", step.Name, err)
				}
				if _, err = tx.ExecContext(ctx, "INSERT INTO sealr_migrations(name,checksum) VALUES ($1,$2)", step.Name, checksum); err != nil {
					return err
				}
			case err != nil:
				return err
			case existing != checksum:
				return fmt.Errorf("migration checksum mismatch: %s", step.Name)
			}
		}
		return nil
	})
}
