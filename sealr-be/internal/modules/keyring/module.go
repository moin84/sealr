package keyring

import (
	"sealr/internal/modules/keyring/internal/application"
	"sealr/internal/modules/keyring/internal/infrastructure/keyfile"
	"sealr/internal/modules/keyring/internal/infrastructure/postgres"
	"sealr/internal/modules/keyring/internal/transport/cli"
	"sealr/internal/platform/command"
	"sealr/internal/platform/database"
)

// Module is the wired keyring module.
type Module struct {
	service *application.KeyringService
}

// New wires the module.
func New(db *database.DB) *Module {
	return &Module{
		service: application.NewKeyringService(postgres.NewRootKeyRepository(db), keyfile.NewStore()),
	}
}

// API returns the module's service for other modules.
func (m *Module) API() API { return m.service }

// Commands returns the module's CLI commands.
func (m *Module) Commands(stdio command.IO) []command.Command {
	return []command.Command{cli.KeygenCommand(m.service, stdio)}
}

// Migrations returns the module's schema migrations.
func Migrations() database.MigrationSource {
	return database.MigrationSource{Module: "keyring", FS: postgres.Migrations()}
}
