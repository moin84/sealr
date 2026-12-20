// Package identity exposes the identity module contract.
package identity

import (
	"context"
	"database/sql"
	infrastructure "sealr/backend/internal/modules/identity/internal/infrastructure"
	"sealr/backend/internal/platform/database"
)

type Registry interface {
	Enable(context.Context, string) error
	RequireEnabled(context.Context, string) error
}

func In(tx *sql.Tx) Registry { return infrastructure.In(tx) }

func SetEnabled(ctx context.Context, db *sql.DB, id string, enabled bool) error {
	return infrastructure.SetEnabled(ctx, db, id, enabled)
}

func Migrations() []database.Migration { return infrastructure.Migrations() }

func Ready(ctx context.Context, db *sql.DB) error { return infrastructure.Ready(ctx, db) }
