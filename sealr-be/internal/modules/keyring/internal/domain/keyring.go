package domain

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
)

const (
	// Version identifies the wrapping scheme described in the package doc.
	Version = 1
	// KDF names the key-derivation function used for the KEK.
	KDF = "hkdf-sha256"

	rootKeySize = 32
	saltSize    = 32
	kekInfo     = "sealr:kek:v1"
	rootKeyAAD  = "sealr:root-key:v1"
)

// Keyring is the persisted, non-secret form of the key hierarchy.
type Keyring struct {
	Version        int
	KDF            string
	KDFSalt        []byte
	WrappedRootKey []byte // nonce || ciphertext || tag
}

// NewKeyring generates a root key and wraps it with mk. The caller must
// clear the returned root key when done.
func NewKeyring(mk MasterKey) (Keyring, []byte, error) {
	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return Keyring{}, nil, fmt.Errorf("generate salt: %w", err)
	}
	aead, err := kekCipher(mk, salt)
	if err != nil {
		return Keyring{}, nil, err
	}
	root := make([]byte, rootKeySize)
	if _, err := rand.Read(root); err != nil {
		return Keyring{}, nil, fmt.Errorf("generate root key: %w", err)
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		clear(root)
		return Keyring{}, nil, fmt.Errorf("generate nonce: %w", err)
	}
	return Keyring{
		Version:        Version,
		KDF:            KDF,
		KDFSalt:        salt,
		WrappedRootKey: aead.Seal(nonce, nonce, root, []byte(rootKeyAAD)),
	}, root, nil
}

// Unwrap recovers the root key, or returns ErrWrongMasterKey. GCM
// authentication also rejects a tampered wrapped key. The caller must clear
// the returned root key when done.
func (k Keyring) Unwrap(mk MasterKey) ([]byte, error) {
	if k.Version != Version || k.KDF != KDF {
		return nil, fmt.Errorf("%w (version %d, kdf %q)", ErrUnsupportedKeyring, k.Version, k.KDF)
	}
	aead, err := kekCipher(mk, k.KDFSalt)
	if err != nil {
		return nil, err
	}
	ns := aead.NonceSize()
	if len(k.WrappedRootKey) < ns+aead.Overhead() {
		return nil, fmt.Errorf("%w: wrapped root key too short", ErrUnsupportedKeyring)
	}
	root, err := aead.Open(nil, k.WrappedRootKey[:ns], k.WrappedRootKey[ns:], []byte(rootKeyAAD))
	if err != nil {
		return nil, ErrWrongMasterKey
	}
	return root, nil
}

// Verify reports whether mk unwraps the root key, without returning it.
func (k Keyring) Verify(mk MasterKey) error {
	root, err := k.Unwrap(mk)
	clear(root)
	return err
}

func kekCipher(mk MasterKey, salt []byte) (cipher.AEAD, error) {
	if len(mk) != MasterKeySize {
		return nil, fmt.Errorf("%w: must be %d bytes", ErrInvalidMasterKey, MasterKeySize)
	}
	kek, err := hkdf.Key(sha256.New, mk, salt, kekInfo, 32)
	if err != nil {
		return nil, fmt.Errorf("derive key-encryption key: %w", err)
	}
	defer clear(kek)
	block, err := aes.NewCipher(kek)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
