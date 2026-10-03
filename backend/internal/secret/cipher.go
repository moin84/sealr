package secret

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/moin84/sealr/backend/internal/crypto"
)

// fileCipher seals and opens values of one file with its project's DEK.
// Each value is bound to its project, file, commit and key (AAD).
type fileCipher struct {
	dek *crypto.DEK
	t   target
}

func (s *Service) cipherFor(t target) (*fileCipher, error) {
	dek, err := s.keys.UnwrapDEK(t.Project.DekWrapped, t.Project.ID)
	if err != nil {
		return nil, err
	}
	return &fileCipher{dek: dek, t: t}, nil
}

// Close wipes the unwrapped key.
func (c *fileCipher) Close() { c.dek.Destroy() }

func (c *fileCipher) aad(commitID uuid.UUID, key string) []byte {
	return crypto.SecretAAD(c.t.Project.ID, c.t.file.ID, commitID, key)
}

func (c *fileCipher) seal(commitID uuid.UUID, key, value string) ([]byte, error) {
	return c.dek.Seal([]byte(value), c.aad(commitID, key))
}

func (c *fileCipher) open(commitID uuid.UUID, key string, sealed []byte) (string, error) {
	pt, err := c.dek.Open(sealed, c.aad(commitID, key))
	if err != nil {
		return "", fmt.Errorf("decrypting %s in commit %s: %w", key, commitID, err)
	}
	return string(pt), nil
}

func (c *fileCipher) openPtr(commitID uuid.UUID, key string, sealed []byte) (*string, error) {
	v, err := c.open(commitID, key, sealed)
	return &v, err
}
