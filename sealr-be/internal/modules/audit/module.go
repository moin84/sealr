package audit

import (
	"sealr/internal/modules/audit/internal/application"
	"sealr/internal/modules/audit/internal/infrastructure/postgres"
	"sealr/internal/platform/database"
)

// Module is the wired audit module.
type Module struct {
	recorder *application.RecorderService
}

// New wires the module.
func New(db *database.DB) *Module {
	return &Module{recorder: application.NewRecorderService(postgres.NewEventRepository(db))}
}

// Recorder returns the module's event recorder for other modules.
func (m *Module) Recorder() Recorder { return m.recorder }

// Migrations returns the module's schema migrations.
func Migrations() database.MigrationSource {
	return database.MigrationSource{Module: "audit", FS: postgres.Migrations()}
}
