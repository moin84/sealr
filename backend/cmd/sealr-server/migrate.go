package main

import (
	"context"
	"fmt"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/spf13/cobra"

	"github.com/moin84/sealr/backend/internal/config"
	"github.com/moin84/sealr/backend/internal/store"
)

func migrateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Manage database schema migrations (run manually before upgrading)",
	}
	cmd.AddCommand(
		&cobra.Command{Use: "up", Short: "Apply all pending migrations", RunE: withMigrator(migrateUp)},
		&cobra.Command{Use: "down", Short: "Roll back the most recent migration", RunE: withMigrator(migrateDown)},
		&cobra.Command{Use: "status", Short: "Show applied and pending migrations", RunE: withMigrator(migrateStatus)},
	)
	return cmd
}

func withMigrator(fn func(context.Context, *store.Migrator) error) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, _ []string) error {
		cfg, err := config.LoadDB()
		if err != nil {
			return err
		}
		pool, err := store.Connect(cmd.Context(), cfg.DatabaseURL)
		if err != nil {
			return err
		}
		defer pool.Close()
		m, err := store.NewMigrator(pool)
		if err != nil {
			return err
		}
		defer m.Close()
		return fn(cmd.Context(), m)
	}
}

func migrateUp(ctx context.Context, m *store.Migrator) error {
	results, err := m.Up(ctx)
	if len(results) == 0 && err == nil {
		fmt.Println("nothing to do")
	}
	for _, r := range results {
		fmt.Println(r)
	}
	return err
}

func migrateDown(ctx context.Context, m *store.Migrator) error {
	r, err := m.Down(ctx)
	if r != nil {
		fmt.Println(r)
	}
	return err
}

func migrateStatus(ctx context.Context, m *store.Migrator) error {
	statuses, err := m.Status(ctx)
	if err != nil {
		return err
	}
	for _, s := range statuses {
		state := "pending"
		if s.State == goose.StateApplied {
			state = "applied " + s.AppliedAt.Format(time.RFC3339)
		}
		fmt.Printf("%05d  %-40s %s\n", s.Source.Version, s.Source.Path, state)
	}
	return nil
}
