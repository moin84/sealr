package keyring

import (
	"context"

	"sealr/internal/modules/keyring/internal/domain"
)

// MasterKey is the operator-held key. Call Destroy when done with it.
type MasterKey = domain.MasterKey

var (
	ErrInvalidMasterKey = domain.ErrInvalidMasterKey
	ErrWrongMasterKey   = domain.ErrWrongMasterKey
	ErrNotInitialized   = domain.ErrNotInitialized
)

// API is what other modules may call.
type API interface {
	// EnsureInitialized creates the keyring from mk if none exists, otherwise
	// verifies mk against it. It reports whether a keyring was created.
	EnsureInitialized(ctx context.Context, mk MasterKey) (created bool, err error)

	// Verify returns ErrNotInitialized or ErrWrongMasterKey on failure.
	Verify(ctx context.Context, mk MasterKey) error

	// ReadMasterKeyFile loads a key file. Warnings are non-fatal problems,
	// such as permissions that let other users read the file.
	ReadMasterKeyFile(path string) (mk MasterKey, warnings []string, err error)

	// DestroyMasterKeyFile overwrites and deletes a key file.
	DestroyMasterKeyFile(path string) error
}

// ParseMasterKey decodes a master key from its textual form.
func ParseMasterKey(text []byte) (MasterKey, error) { return domain.ParseMasterKey(text) }
