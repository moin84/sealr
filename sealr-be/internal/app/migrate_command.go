package app

import (
	"context"
	"fmt"

	"sealr/internal/platform/command"
	"sealr/internal/platform/database"
)

// migrateCommand lives in the composition root because it spans every
// module's migrations.
func migrateCommand(db *database.DB, m *database.Migrator, stdio command.IO) command.Command {
	return command.Command{
		Name:    "migrate",
		Summary: "Apply database migrations",
		Usage:   "Applies all pending schema migrations. Safe to run repeatedly.",
		Run: func(ctx context.Context) error {
			return runMigrations(ctx, db, m, stdio, true)
		},
	}
}

func runMigrations(ctx context.Context, db *database.DB, m *database.Migrator, stdio command.IO, verbose bool) error {
	if err := db.Ping(ctx); err != nil {
		return err
	}
	applied, err := m.Migrate(ctx)
	if err != nil {
		return err
	}
	for _, a := range applied {
		fmt.Fprintln(stdio.Stderr, "applied migration", a)
	}
	if verbose && len(applied) == 0 {
		fmt.Fprintln(stdio.Stderr, "Database is up to date.")
	}
	return nil
}
