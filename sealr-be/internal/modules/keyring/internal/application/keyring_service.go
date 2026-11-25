package application

import (
	"context"
	"errors"

	"sealr/internal/modules/keyring/internal/domain"
)

// KeyringService manages the key hierarchy and master key files.
type KeyringService struct {
	rootKeys RootKeyRepository
	files    KeyFileStore
}

func NewKeyringService(rootKeys RootKeyRepository, files KeyFileStore) *KeyringService {
	return &KeyringService{rootKeys: rootKeys, files: files}
}

// EnsureInitialized creates the keyring from mk if none exists, otherwise
// verifies that mk matches it. It reports whether a keyring was created.
func (s *KeyringService) EnsureInitialized(ctx context.Context, mk domain.MasterKey) (created bool, err error) {
	existing, err := s.rootKeys.Get(ctx)
	switch {
	case err == nil:
		return false, existing.Verify(mk)
	case !errors.Is(err, domain.ErrNotInitialized):
		return false, err
	}

	kr, root, err := domain.NewKeyring(mk)
	if err != nil {
		return false, err
	}
	clear(root) // not needed yet; secret encryption will unwrap it on demand
	if err := s.rootKeys.Create(ctx, kr); err != nil {
		return false, err
	}
	return true, nil
}

// Verify checks mk against the stored keyring. It returns
// domain.ErrNotInitialized if there is none, or domain.ErrWrongMasterKey.
func (s *KeyringService) Verify(ctx context.Context, mk domain.MasterKey) error {
	kr, err := s.rootKeys.Get(ctx)
	if err != nil {
		return err
	}
	return kr.Verify(mk)
}

// GenerateMasterKey returns a new random master key. The caller must
// Destroy it when done.
func (s *KeyringService) GenerateMasterKey() (domain.MasterKey, error) {
	return domain.GenerateMasterKey()
}

// GenerateMasterKeyFile writes a new random master key to path.
func (s *KeyringService) GenerateMasterKeyFile(path string) error {
	mk, err := domain.GenerateMasterKey()
	if err != nil {
		return err
	}
	defer mk.Destroy()
	return s.files.Write(path, mk)
}

// ReadMasterKeyFile loads a master key file.
func (s *KeyringService) ReadMasterKeyFile(path string) (domain.MasterKey, []string, error) {
	return s.files.Read(path)
}

// DestroyMasterKeyFile overwrites and deletes a master key file.
func (s *KeyringService) DestroyMasterKeyFile(path string) error {
	return s.files.Destroy(path)
}
