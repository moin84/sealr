// Package crypto implements Sealr's envelope encryption.
//
// The instance MASTER_KEY never touches a secret directly. It only wraps
// per-project data encryption keys (DEKs); DEKs encrypt secret values.
// Everything uses AES-256-GCM with a fresh random 96-bit nonce, and every
// ciphertext is bound to where it lives through additional authenticated data
// (AAD), so a ciphertext copied to another project, file, commit or key fails
// to decrypt.
//
// Sealed format: version(1) || nonce(12) || ciphertext || tag(16).
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
)

const (
	KeySize     = 32
	nonceSize   = 12
	formatV1    = 0x01
	sealedExtra = 1 + nonceSize + 16
)

var (
	ErrKeySize    = errors.New("crypto: key must be 32 bytes")
	ErrMalformed  = errors.New("crypto: malformed ciphertext")
	ErrDecryption = errors.New("crypto: decryption failed (wrong key or tampered data)")
)

// Seal encrypts plaintext with key, binding it to aad.
func Seal(key, plaintext, aad []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 1+nonceSize, sealedExtra+len(plaintext))
	out[0] = formatV1
	if _, err := rand.Read(out[1 : 1+nonceSize]); err != nil {
		return nil, fmt.Errorf("crypto: reading nonce: %w", err)
	}
	return gcm.Seal(out, out[1:1+nonceSize], plaintext, aad), nil
}

// Open decrypts a value produced by Seal. It fails if key, aad or any byte of
// sealed differs from what was used to seal it.
func Open(key, sealed, aad []byte) ([]byte, error) {
	if len(sealed) < sealedExtra || sealed[0] != formatV1 {
		return nil, ErrMalformed
	}
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	pt, err := gcm.Open(nil, sealed[1:1+nonceSize], sealed[1+nonceSize:], aad)
	if err != nil {
		return nil, ErrDecryption
	}
	return pt, nil
}

func newGCM(key []byte) (cipher.AEAD, error) {
	if len(key) != KeySize {
		return nil, ErrKeySize
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// GenerateMasterKey returns a new random 32-byte key.
func GenerateMasterKey() ([]byte, error) {
	k := make([]byte, KeySize)
	if _, err := rand.Read(k); err != nil {
		return nil, err
	}
	return k, nil
}
