package identity

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"

	"golang.org/x/crypto/hkdf"
)

var ErrBundle = errors.New("invalid encrypted identity bundle")

var bundlePrefix = []byte("sealr/identity-bundle/v1\n")

const maxIdentityBundle = 1024

// EncryptBundle uses the OPAQUE client-only export key to protect an account's
// private identity. The export key itself is never sent to the backend.
func EncryptBundle(exportKey []byte, accountID string, plaintext []byte) ([]byte, error) {
	if len(exportKey) < 32 || accountID == "" || len(accountID) > 128 || len(plaintext) == 0 || len(plaintext) > maxIdentityBundle {
		return nil, ErrBundle
	}
	key, err := bundleKey(exportKey, accountID)
	if err != nil {
		return nil, ErrBundle
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, ErrBundle
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, ErrBundle
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return nil, err
	}
	sealed := gcm.Seal(nil, nonce, plaintext, bundleAAD(accountID))
	out := make([]byte, 0, len(bundlePrefix)+len(nonce)+len(sealed))
	out = append(out, bundlePrefix...)
	out = append(out, nonce...)
	out = append(out, sealed...)
	return out, nil
}

// DecryptBundle opens a user's private identity bundle using the client-only
// OPAQUE export key returned after a successful password exchange.
func DecryptBundle(exportKey []byte, accountID string, encrypted []byte) ([]byte, error) {
	minimum := len(bundlePrefix) + 12 + 16
	if len(exportKey) < 32 || accountID == "" || len(accountID) > 128 || len(encrypted) < minimum ||
		len(encrypted) > len(bundlePrefix)+12+maxIdentityBundle+16 || !bytes.HasPrefix(encrypted, bundlePrefix) {
		return nil, ErrBundle
	}
	key, err := bundleKey(exportKey, accountID)
	if err != nil {
		return nil, ErrBundle
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, ErrBundle
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, ErrBundle
	}
	start := len(bundlePrefix)
	end := start + gcm.NonceSize()
	plaintext, err := gcm.Open(nil, encrypted[start:end], encrypted[end:], bundleAAD(accountID))
	if err != nil || len(plaintext) > maxIdentityBundle {
		return nil, ErrBundle
	}
	return plaintext, nil
}

func bundleKey(exportKey []byte, accountID string) ([]byte, error) {
	salt := sha256.Sum256([]byte("sealr/identity-bundle-salt/v1\n" + accountID))
	reader := hkdf.New(sha256.New, exportKey, salt[:], []byte("sealr/identity-bundle-key/v1"))
	key := make([]byte, 32)
	if _, err := io.ReadFull(reader, key); err != nil {
		return nil, err
	}
	return key, nil
}

func bundleAAD(accountID string) []byte {
	return []byte(fmt.Sprintf("sealr/identity-bundle-aad/v1\n%s", accountID))
}
