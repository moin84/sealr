package cli

import (
	"context"

	"sealr/internal/modules/identity/internal/application"
	"sealr/internal/modules/keyring"
)

// SuperAdminService is the part of application.SuperAdminService this package uses.
type SuperAdminService interface {
	Get(ctx context.Context) (application.SuperAdmin, error)
	VerifyMasterKey(ctx context.Context, mk keyring.MasterKey) error
	Create(ctx context.Context, cmd application.CreateSuperAdminCommand) (application.CreateSuperAdminResult, error)
	Update(ctx context.Context, cmd application.UpdateSuperAdminCommand) (application.UpdateSuperAdminResult, error)
}

// MasterKeyFiles is the part of keyring.API this package uses.
type MasterKeyFiles interface {
	ReadMasterKeyFile(path string) (keyring.MasterKey, []string, error)
	DestroyMasterKeyFile(path string) error
}

// UI is the terminal interaction this package needs.
type UI interface {
	Interactive() bool
	Printf(format string, args ...any)
	Println(args ...any)
	Prompt(label string) (string, error)
	PromptSecret(label string) ([]byte, error)
	Confirm(label string) (bool, error)
	ReadLine() ([]byte, error)
}
