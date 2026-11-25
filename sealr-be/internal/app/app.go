package app

import (
	"context"

	"sealr/internal/modules/audit"
	"sealr/internal/modules/identity"
	"sealr/internal/modules/keyring"
	"sealr/internal/platform/command"
	"sealr/internal/platform/config"
	"sealr/internal/platform/database"
)

const programName = "sealr"

// Run executes the CLI and returns the process exit code.
func Run(ctx context.Context, args []string, version string, cfg config.Config, stdio command.IO) int {
	db := database.New(cfg.DatabaseURL)
	defer db.Close()

	// Modules, in dependency order. Modules reach each other only through
	// the public APIs passed here.
	auditModule := audit.New(db)
	keyringModule := keyring.New(db)
	identityModule := identity.New(identity.Deps{
		DB:      db,
		Keyring: keyringModule.API(),
		Audit:   auditModule.Recorder(),
		Config:  identity.Config{DefaultMasterKeyFile: cfg.MasterKeyFile},
	})

	migrator := database.NewMigrator(db,
		audit.Migrations(),
		keyring.Migrations(),
		identity.Migrations(),
	)

	router := command.NewRouter(programName, version, stdio)
	router.BeforeDatabase(func(ctx context.Context) error {
		return runMigrations(ctx, db, migrator, stdio, false)
	})
	router.Register(migrateCommand(db, migrator, stdio))
	router.Register(keyringModule.Commands(stdio)...)
	router.Register(identityModule.Commands(stdio)...)

	return exitCode(router.Run(ctx, args), stdio)
}
