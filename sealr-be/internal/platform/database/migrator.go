package database

import (
	"context"
	"fmt"
	"io/fs"
	"sort"
	"strings"
)

// migrationLockID serialises concurrent migrators via pg_advisory_xact_lock.
const migrationLockID int64 = 0x5ea1_0001

// MigrationSource is one module's set of SQL migrations. Files are applied in
// lexical order of name (0001_x.sql, 0002_y.sql, ...). Each module owns its
// own Postgres schema and must not reference another module's tables.
type MigrationSource struct {
	Module string
	FS     fs.FS
}

// AppliedMigration identifies a migration applied by a Migrate call.
type AppliedMigration struct {
	Module  string
	Version string
}

func (m AppliedMigration) String() string { return m.Module + "/" + m.Version }

// Migrator applies module migrations.
type Migrator struct {
	db      *DB
	sources []MigrationSource
}

// NewMigrator returns a migrator that applies sources in the given order.
func NewMigrator(db *DB, sources ...MigrationSource) *Migrator {
	return &Migrator{db: db, sources: sources}
}

// Migrate applies every pending migration in a single transaction.
func (m *Migrator) Migrate(ctx context.Context) ([]AppliedMigration, error) {
	if err := m.validate(); err != nil {
		return nil, err
	}
	var applied []AppliedMigration
	err := m.db.WithinTx(ctx, func(ctx context.Context) error {
		q, err := m.db.Querier(ctx)
		if err != nil {
			return err
		}
		if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, migrationLockID); err != nil {
			return fmt.Errorf("acquire migration lock: %w", err)
		}
		if _, err := q.Exec(ctx, `CREATE TABLE IF NOT EXISTS public.schema_migrations (
			module     text        NOT NULL,
			version    text        NOT NULL,
			applied_at timestamptz NOT NULL DEFAULT now(),
			PRIMARY KEY (module, version)
		)`); err != nil {
			return fmt.Errorf("create schema_migrations: %w", err)
		}
		for _, src := range m.sources {
			names, err := fs.Glob(src.FS, "*.sql")
			if err != nil {
				return err
			}
			sort.Strings(names)
			for _, name := range names {
				version := strings.TrimSuffix(name, ".sql")
				var done bool
				if err := q.QueryRow(ctx,
					`SELECT EXISTS (SELECT 1 FROM public.schema_migrations WHERE module = $1 AND version = $2)`,
					src.Module, version).Scan(&done); err != nil {
					return err
				}
				if done {
					continue
				}
				sql, err := fs.ReadFile(src.FS, name)
				if err != nil {
					return err
				}
				if _, err := q.Exec(ctx, string(sql)); err != nil {
					return fmt.Errorf("apply migration %s/%s: %w", src.Module, version, err)
				}
				if _, err := q.Exec(ctx,
					`INSERT INTO public.schema_migrations (module, version) VALUES ($1, $2)`,
					src.Module, version); err != nil {
					return err
				}
				applied = append(applied, AppliedMigration{Module: src.Module, Version: version})
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return applied, nil
}

func (m *Migrator) validate() error {
	seen := make(map[string]bool, len(m.sources))
	for _, s := range m.sources {
		if s.Module == "" || s.FS == nil {
			return fmt.Errorf("invalid migration source %q", s.Module)
		}
		if seen[s.Module] {
			return fmt.Errorf("duplicate migration source %q", s.Module)
		}
		seen[s.Module] = true
	}
	return nil
}
