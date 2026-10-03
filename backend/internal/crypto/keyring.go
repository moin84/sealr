package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/awnumar/memguard"
	"github.com/google/uuid"
)

// Keyring holds the master key inside a memguard enclave: encrypted in
// memory, decrypted into locked, guarded pages only while in use.
type Keyring struct {
	master *memguard.Enclave
	id     string
}

// NewKeyring takes ownership of masterKey and wipes the caller's copy.
func NewKeyring(masterKey []byte) (*Keyring, error) {
	if len(masterKey) != KeySize {
		memguard.WipeBytes(masterKey)
		return nil, ErrKeySize
	}
	mac := hmac.New(sha256.New, masterKey)
	mac.Write([]byte("sealr/key-id/v1"))
	id := hex.EncodeToString(mac.Sum(nil)[:8])
	return &Keyring{master: memguard.NewEnclave(masterKey), id: id}, nil
}

// ID is a short, non-secret fingerprint of the master key, safe to log.
func (k *Keyring) ID() string { return k.id }

// NewWrappedDEK generates a random DEK for a project and returns it wrapped.
func (k *Keyring) NewWrappedDEK(projectID uuid.UUID) ([]byte, error) {
	dek := memguard.NewBufferRandom(KeySize)
	defer dek.Destroy()
	return k.wrap(dek.Bytes(), projectID)
}

func (k *Keyring) wrap(dek []byte, projectID uuid.UUID) ([]byte, error) {
	mk, err := k.master.Open()
	if err != nil {
		return nil, fmt.Errorf("crypto: opening master key: %w", err)
	}
	defer mk.Destroy()
	return Seal(mk.Bytes(), dek, DEKAAD(projectID))
}

// DEK is an unwrapped project key in locked memory. Call Destroy when done.
type DEK struct{ buf *memguard.LockedBuffer }

func (d *DEK) Destroy() { d.buf.Destroy() }

func (d *DEK) Seal(plaintext, aad []byte) ([]byte, error) { return Seal(d.buf.Bytes(), plaintext, aad) }

func (d *DEK) Open(sealed, aad []byte) ([]byte, error) { return Open(d.buf.Bytes(), sealed, aad) }

// UnwrapDEK decrypts a project's DEK into locked memory.
func (k *Keyring) UnwrapDEK(wrapped []byte, projectID uuid.UUID) (*DEK, error) {
	mk, err := k.master.Open()
	if err != nil {
		return nil, fmt.Errorf("crypto: opening master key: %w", err)
	}
	defer mk.Destroy()
	raw, err := Open(mk.Bytes(), wrapped, DEKAAD(projectID))
	if err != nil {
		return nil, err
	}
	if len(raw) != KeySize {
		memguard.WipeBytes(raw)
		return nil, ErrMalformed
	}
	return &DEK{buf: memguard.NewBufferFromBytes(raw)}, nil
}

// Rewrap moves a wrapped DEK from this keyring's master key to next's,
// without the DEK (or any secret) ever leaving locked memory.
func (k *Keyring) Rewrap(wrapped []byte, projectID uuid.UUID, next *Keyring) ([]byte, error) {
	dek, err := k.UnwrapDEK(wrapped, projectID)
	if err != nil {
		return nil, err
	}
	defer dek.Destroy()
	return next.wrap(dek.buf.Bytes(), projectID)
}
