package projects

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"io"

	"filippo.io/age"

	"sealr/backend/protocol/identity"
)

const (
	ProjectKeySize = 32
	snapshotNonce  = 12
	maxProjectKey  = 256
	maxKeyEnvelope = 4096
)

var (
	ErrSnapshot = errors.New("invalid encrypted snapshot")
	keyDomain   = []byte("sealr/project-key/v2\n")
)

// EncryptSnapshot encrypts one environment snapshot. The project and
// environment are authenticated as context, preventing ciphertext swaps.
func EncryptSnapshot(key []byte, project, environment string, plaintext []byte) ([]byte, error) {
	if len(key) != ProjectKeySize || !Name.MatchString(project) || !EnvironmentV2(environment) || len(plaintext) > MaxFile {
		return nil, ErrInvalid
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, snapshotNonce)
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	sealed := gcm.Seal(nil, nonce, plaintext, snapshotAAD(project, environment))
	result := make([]byte, 0, len(snapshotV2Prefix)+len(nonce)+len(sealed))
	result = append(result, snapshotV2Prefix...)
	result = append(result, nonce...)
	result = append(result, sealed...)
	return result, nil
}

// DecryptSnapshot authenticates the project and environment before returning plaintext.
func DecryptSnapshot(key []byte, project, environment string, encrypted []byte) ([]byte, error) {
	minSize := len(snapshotV2Prefix) + snapshotNonce + 16
	if len(key) != ProjectKeySize || !Name.MatchString(project) || !EnvironmentV2(environment) ||
		len(encrypted) < minSize || len(encrypted) > MaxFile+minSize || !bytes.HasPrefix(encrypted, snapshotV2Prefix) {
		return nil, ErrSnapshot
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, ErrSnapshot
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, ErrSnapshot
	}
	start := len(snapshotV2Prefix)
	end := start + snapshotNonce
	plaintext, err := gcm.Open(nil, encrypted[start:end], encrypted[end:], snapshotAAD(project, environment))
	if err != nil || len(plaintext) > MaxFile {
		return nil, ErrSnapshot
	}
	return plaintext, nil
}

// WrapProjectKey encrypts a project key for one public account identity.
func WrapProjectKey(project, member string, key []byte) ([]byte, error) {
	if !Name.MatchString(project) || len(key) != ProjectKeySize {
		return nil, ErrInvalid
	}
	_, recipient, err := identity.Parse(member)
	if err != nil {
		return nil, ErrInvalid
	}
	plain := make([]byte, 0, len(keyDomain)+len(project)+len(member)+len(key)+2)
	plain = append(plain, keyDomain...)
	plain = append(plain, project...)
	plain = append(plain, '\n')
	plain = append(plain, member...)
	plain = append(plain, '\n')
	plain = append(plain, key...)
	var out bytes.Buffer
	w, err := age.Encrypt(&out, recipient)
	if err != nil {
		return nil, err
	}
	if _, err = w.Write(plain); err != nil {
		return nil, err
	}
	if err = w.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// UnwrapProjectKey decrypts a member-specific project key envelope.
func UnwrapProjectKey(envelope []byte, project, member string, private age.Identity) ([]byte, error) {
	if len(envelope) == 0 || len(envelope) > maxKeyEnvelope || !Name.MatchString(project) {
		return nil, ErrInvalid
	}
	if _, _, err := identity.Parse(member); err != nil {
		return nil, ErrInvalid
	}
	r, err := age.Decrypt(bytes.NewReader(envelope), private)
	if err != nil {
		return nil, ErrInvalid
	}
	plain, err := io.ReadAll(io.LimitReader(r, maxProjectKey+1))
	if err != nil || len(plain) > maxProjectKey {
		return nil, ErrInvalid
	}
	prefix := fmt.Sprintf("%s%s\n%s\n", keyDomain, project, member)
	if !bytes.HasPrefix(plain, []byte(prefix)) || len(plain)-len(prefix) != ProjectKeySize {
		return nil, ErrInvalid
	}
	return append([]byte(nil), plain[len(prefix):]...), nil
}

func snapshotAAD(project, environment string) []byte {
	return []byte(fmt.Sprintf("sealr/snapshot-aad/v2\n%s\n%s", project, environment))
}
