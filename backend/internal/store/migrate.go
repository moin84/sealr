package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/moin84/sealr/backend/internal/db/migrations"
)

// Migrator wraps goose. Migrations only run through explicit commands;
// the server never applies them on its own.
type Migrator struct {
	*goose.Provider
	close func() error
}

func NewMigrator(pool *pgxpool.Pool) (*Migrator, error) {
	db := stdlib.OpenDBFromPool(pool)
	p, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Migrator{Provider: p, close: db.Close}, nil
}

func (m *Migrator) Close() error { return m.close() }

// EnsureCurrent fails if the database schema is not at the latest version.
func EnsureCurrent(ctx context.Context, pool *pgxpool.Pool) error {
	m, err := NewMigrator(pool)
	if err != nil {
		return err
	}
	defer m.Close()
	current, target, err := m.GetVersions(ctx)
	if err != nil {
		return fmt.Errorf("reading schema version: %w", err)
	}
	if current != target {
		return fmt.Errorf("database schema is at version %d but this server needs %d; run `sealr-server migrate up` first", current, target)
	}
	return nil
}
