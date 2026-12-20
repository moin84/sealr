// Package revisions exposes the revisions module contract.
package revisions

import (
	"context"
	"database/sql"
	infrastructure "sealr/backend/internal/modules/revisions/internal/infrastructure"
	"sealr/backend/internal/platform/database"
	"sealr/backend/protocol/projects"
)

type Journal interface {
	Load(context.Context, string) ([]projects.Event, error)
	Append(context.Context, int, projects.Event) error
}

func In(tx *sql.Tx) Journal { return infrastructure.In(tx) }

func Migrations() []database.Migration { return infrastructure.Migrations() }

func Ready(ctx context.Context, db *sql.DB) error { return infrastructure.Ready(ctx, db) }
