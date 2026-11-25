package application

import (
	"time"

	"sealr/internal/modules/keyring"
)

// Audit actions emitted by this service.
const (
	ActionSuperAdminCreated = "super_admin.created"
	ActionSuperAdminUpdated = "super_admin.updated"
	auditTargetUser         = "user"
)

// Field names reported in UpdateSuperAdminResult.Changed and audit details.
const (
	FieldEmail    = "email"
	FieldPassword = "password"
)

// SuperAdmin is the read model returned to callers. It never carries the hash.
type SuperAdmin struct {
	ID        string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// CreateSuperAdminCommand is the input to SuperAdminService.Create.
type CreateSuperAdminCommand struct {
	Actor     string
	Email     string
	Password  []byte
	MasterKey keyring.MasterKey
}

// CreateSuperAdminResult is the output of SuperAdminService.Create.
type CreateSuperAdminResult struct {
	SuperAdmin     SuperAdmin
	KeyringCreated bool
}

// UpdateSuperAdminCommand changes the email and/or password. A nil Email or
// Password leaves that field unchanged. MasterKey is always required: it is
// what authorises the change.
type UpdateSuperAdminCommand struct {
	Actor     string
	MasterKey keyring.MasterKey
	Email     *string
	Password  []byte
}

// UpdateSuperAdminResult is the output of SuperAdminService.Update.
type UpdateSuperAdminResult struct {
	SuperAdmin SuperAdmin
	Changed    []string // empty if nothing differed
}
