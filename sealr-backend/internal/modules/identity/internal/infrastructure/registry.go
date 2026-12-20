// Package identity owns instance enrollment. It grants no project permissions.
package identity

import (
	"context"
	"database/sql"
	"errors"

	"sealr/backend/internal/platform/database"
	keys "sealr/backend/protocol/identity"
	"sealr/backend/protocol/projects"
)

type Registry struct{ tx *sql.Tx }

func In(tx *sql.Tx) Registry { return Registry{tx: tx} }

func (r Registry) Enable(ctx context.Context, id string) error {
	if _, _, err := keys.Parse(id); err != nil {
		return err
	}
	_, err := r.tx.ExecContext(ctx, `INSERT INTO principals(id,enabled) VALUES($1,TRUE)
ON CONFLICT(id) DO UPDATE SET enabled=TRUE`, id)
	return err
}

// RequireEnabled holds a shared lock until the caller's transaction ends.
// Disable cannot complete while an authorized operation is still committing.
func (r Registry) RequireEnabled(ctx context.Context, id string) error {
	if _, err := r.tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock_shared(hashtextextended($1,1))", id); err != nil {
		return err
	}
	var enabled bool
	err := r.tx.QueryRowContext(ctx, "SELECT enabled FROM principals WHERE id=$1", id).Scan(&enabled)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !enabled {
		return projects.ErrDenied
	}
	return err
}

func SetEnabled(ctx context.Context, db *sql.DB, id string, enabled bool) error {
	if _, _, err := keys.Parse(id); err != nil {
		return err
	}
	return database.Within(ctx, db, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,1))", id); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO principals(id,enabled) VALUES($1,$2)
   ON CONFLICT(id) DO UPDATE SET enabled=EXCLUDED.enabled`, id, enabled)
		return err
	})
}
