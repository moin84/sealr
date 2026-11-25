// Package application holds the keyring use cases and the ports they need.
package application

import (
	"context"

	"sealr/internal/modules/keyring/internal/domain"
)

// RootKeyRepository persists the singleton keyring.
type RootKeyRepository interface {
	// Get returns domain.ErrNotInitialized if no keyring exists.
	Get(ctx context.Context) (domain.Keyring, error)
	// Create returns domain.ErrAlreadyInitialized if one exists.
	Create(ctx context.Context, k domain.Keyring) error
}

// KeyFileStore reads, writes and destroys master key files.
type KeyFileStore interface {
	// Write creates path (mode 0600) and fails if it already exists.
	Write(path string, mk domain.MasterKey) error
	// Read loads a key file; warnings are non-fatal.
	Read(path string) (mk domain.MasterKey, warnings []string, err error)
	// Destroy overwrites and deletes a key file.
	Destroy(path string) error
}
