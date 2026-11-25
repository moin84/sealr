// Package application holds the identity use cases. It depends only on the
// domain, on ports declared here, and on other modules' public APIs.
package application

import (
	"context"

	"sealr/internal/modules/audit"
	"sealr/internal/modules/identity/internal/domain"
	"sealr/internal/modules/keyring"
)

// UserRepository persists users.
type UserRepository interface {
	// FindSuperAdmin returns domain.ErrSuperAdminNotFound if there is none.
	FindSuperAdmin(ctx context.Context) (*domain.User, error)
	// LockSuperAdmin is FindSuperAdmin with a row lock; call it inside a transaction.
	LockSuperAdmin(ctx context.Context) (*domain.User, error)
	// Create sets ID and timestamps. It returns domain.ErrSuperAdminExists or
	// domain.ErrEmailTaken on conflict.
	Create(ctx context.Context, u *domain.User) error
	// Update saves email and password hash and refreshes UpdatedAt.
	Update(ctx context.Context, u *domain.User) error
}

// PasswordHasher hashes and verifies passwords.
type PasswordHasher interface {
	Hash(pw []byte) (string, error)
	Verify(pw []byte, encoded string) (bool, error)
}

// Keyring is the part of the keyring module this module needs.
type Keyring interface {
	EnsureInitialized(ctx context.Context, mk keyring.MasterKey) (created bool, err error)
	Verify(ctx context.Context, mk keyring.MasterKey) error
}

// AuditLog records audit events.
type AuditLog interface {
	Record(ctx context.Context, e audit.Event) error
}

// TxManager runs fn in a transaction that repositories in every module join.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}
