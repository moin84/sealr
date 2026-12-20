// Package audit exposes the audit module contract.
package audit

import (
	"context"
	"database/sql"
	"io"
	infrastructure "sealr/backend/internal/modules/audit/internal/infrastructure"
	"sealr/backend/internal/platform/database"
	"time"
)

type Recorder interface {
	Access(actor, project string, write bool, status int)
	Enrollment(id string, enabled, success bool)
	Prune(context.Context, time.Time) (int64, error)
	Maintain(context.Context, time.Duration)
}

func NewRecorder(db *sql.DB, out io.Writer) Recorder { return infrastructure.NewRecorder(db, out) }

func Migrations() []database.Migration { return infrastructure.Migrations() }

func Ready(ctx context.Context, db *sql.DB) error { return infrastructure.Ready(ctx, db) }
