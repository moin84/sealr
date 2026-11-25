package identity

import (
	"sealr/internal/modules/audit"
	"sealr/internal/modules/identity/internal/application"
	"sealr/internal/modules/identity/internal/infrastructure/argon2"
	"sealr/internal/modules/identity/internal/infrastructure/postgres"
	"sealr/internal/modules/identity/internal/transport/cli"
	"sealr/internal/modules/keyring"
	"sealr/internal/platform/command"
	"sealr/internal/platform/database"
)

// Config is the module's configuration.
type Config struct {
	// DefaultMasterKeyFile is the default for `superadmin --master-key-file`.
	DefaultMasterKeyFile string
}

// Deps are the module's collaborators, supplied by the composition root.
type Deps struct {
	DB      *database.DB
	Keyring keyring.API
	Audit   audit.Recorder
	Config  Config
}

// Module is the wired identity module.
type Module struct {
	superAdmins *application.SuperAdminService
	keyring     keyring.API
	config      Config
}

// New wires the module.
func New(d Deps) *Module {
	return &Module{
		superAdmins: application.NewSuperAdminService(
			postgres.NewUserRepository(d.DB),
			argon2.New(argon2.DefaultParams),
			d.Keyring,
			d.Audit,
			d.DB,
		),
		keyring: d.Keyring,
		config:  d.Config,
	}
}

// Commands returns the module's CLI commands.
func (m *Module) Commands(stdio command.IO) []command.Command {
	return []command.Command{
		cli.SuperAdminCommand(m.superAdmins, m.keyring, stdio.Terminal, m.config.DefaultMasterKeyFile),
	}
}

// Migrations returns the module's schema migrations.
func Migrations() database.MigrationSource {
	return database.MigrationSource{Module: "identity", FS: postgres.Migrations()}
}
