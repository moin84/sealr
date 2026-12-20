// Package identity binds independent signing and age keys in one public ID.
package identity

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"

	"filippo.io/age"

	public "sealr/backend/protocol/identity"
	"sealr/backend/protocol/projects"
)

var ErrInvalid = errors.New("invalid identity or encrypted data")

var identityBundlePrefix = []byte("sealr/account-identity/v1\n")

type Keys struct {
	signing ed25519.PrivateKey
	decrypt *age.X25519Identity
}

func Generate() (*Keys, error) {
	_, s, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	d, err := age.GenerateX25519Identity()
	if err != nil {
		return nil, err
	}
	return &Keys{s, d}, nil
}

func (k *Keys) ID() string {
	return public.Format(k.signing.Public().(ed25519.PublicKey), k.decrypt.Recipient())
}

// ExportBundle returns the private account identity in the portable format
// shared with the browser. Callers must encrypt it before storing or exporting.
func (k *Keys) ExportBundle() ([]byte, error) {
	if k == nil || len(k.signing) != ed25519.PrivateKeySize || k.decrypt == nil {
		return nil, ErrInvalid
	}
	decrypt := []byte(k.decrypt.String())
	if len(decrypt) == 0 || len(decrypt) > 128 {
		return nil, ErrInvalid
	}
	out := make([]byte, len(identityBundlePrefix)+ed25519.SeedSize+2+len(decrypt))
	copy(out, identityBundlePrefix)
	pos := len(identityBundlePrefix)
	copy(out[pos:], k.signing.Seed())
	pos += ed25519.SeedSize
	binary.BigEndian.PutUint16(out[pos:pos+2], uint16(len(decrypt)))
	copy(out[pos+2:], decrypt)
	return out, nil
}

// ImportBundle reconstructs a portable account identity created by the CLI or
// browser. It does not decrypt the OPAQUE-protected outer identity bundle.
func ImportBundle(data []byte) (*Keys, error) {
	minimum := len(identityBundlePrefix) + ed25519.SeedSize + 2 + 1
	if len(data) < minimum || len(data) > minimum+127 || !bytes.HasPrefix(data, identityBundlePrefix) {
		return nil, ErrInvalid
	}
	pos := len(identityBundlePrefix)
	seed := data[pos : pos+ed25519.SeedSize]
	pos += ed25519.SeedSize
	length := int(binary.BigEndian.Uint16(data[pos : pos+2]))
	pos += 2
	if length < 1 || length > 128 || pos+length != len(data) {
		return nil, ErrInvalid
	}
	decrypt, err := age.ParseX25519Identity(string(data[pos:]))
	if err != nil || decrypt.String() != string(data[pos:]) {
		return nil, ErrInvalid
	}
	return &Keys{ed25519.NewKeyFromSeed(seed), decrypt}, nil
}

// ProtectAccountIdentity encrypts the portable private identity for storage
// using the client-only OPAQUE export key.
func (k *Keys) ProtectAccountIdentity(exportKey []byte, accountID string) ([]byte, error) {
	bundle, err := k.ExportBundle()
	if err != nil {
		return nil, err
	}
	return public.EncryptBundle(exportKey, accountID, bundle)
}

// UnlockAccountIdentity decrypts the portable identity returned by the
// account service after OPAQUE login.
func UnlockAccountIdentity(exportKey []byte, accountID string, encrypted []byte) (*Keys, error) {
	bundle, err := public.DecryptBundle(exportKey, accountID, encrypted)
	if err != nil {
		return nil, ErrInvalid
	}
	return ImportBundle(bundle)
}

// WrapProjectKey creates a recipient-specific encrypted copy of a project's
// active key for this identity.
func (k *Keys) WrapProjectKey(project string, key []byte) ([]byte, error) {
	return projects.WrapProjectKey(project, k.ID(), key)
}

// UnwrapProjectKey opens this identity's recipient-specific key grant.
func (k *Keys) UnwrapProjectKey(project string, envelope []byte) ([]byte, error) {
	return projects.UnwrapProjectKey(envelope, project, k.ID(), k.decrypt)
}

// EncryptSnapshot encrypts an environment snapshot with the active project key.
func EncryptSnapshot(key []byte, project, environment string, plaintext []byte) ([]byte, error) {
	return projects.EncryptSnapshot(key, project, environment, plaintext)
}

// DecryptSnapshot authenticates and opens an environment snapshot locally.
func DecryptSnapshot(key []byte, project, environment string, ciphertext []byte) ([]byte, error) {
	return projects.DecryptSnapshot(key, project, environment, ciphertext)
}

func (k *Keys) Sign(data []byte) []byte { return ed25519.Sign(k.signing, data) }

func Encrypt(data []byte, recipients ...age.Recipient) ([]byte, error) {
	var b bytes.Buffer
	w, e := age.Encrypt(&b, recipients...)
	if e != nil {
		return nil, e
	}
	if _, e = w.Write(data); e != nil {
		return nil, e
	}
	if e = w.Close(); e != nil {
		return nil, e
	}
	return b.Bytes(), nil
}

func open(data []byte, key age.Identity, limit int64) ([]byte, error) {
	r, e := age.Decrypt(bytes.NewReader(data), key)
	if e != nil {
		return nil, ErrInvalid
	}
	out, e := io.ReadAll(io.LimitReader(r, limit+1))
	if e != nil || int64(len(out)) > limit {
		return nil, ErrInvalid
	}
	return out, nil
}

func (k *Keys) Decrypt(data []byte, limit int64) ([]byte, error) { return open(data, k.decrypt, limit) }

func (k *Keys) Lock(pass string) ([]byte, error) {
	if len(pass) < 16 {
		return nil, errors.New("passphrase must be at least 16 bytes")
	}
	r, e := age.NewScryptRecipient(pass)
	if e != nil {
		return nil, e
	}
	return Encrypt(append(k.signing.Seed(), k.decrypt.String()...), r)
}

func Unlock(data []byte, pass string) (*Keys, error) {
	i, e := age.NewScryptIdentity(pass)
	if e != nil {
		return nil, ErrInvalid
	}
	i.SetMaxWorkFactor(18)
	b, e := open(data, i, 256)
	if e != nil || len(b) <= ed25519.SeedSize {
		return nil, ErrInvalid
	}
	d, e := age.ParseX25519Identity(string(b[ed25519.SeedSize:]))
	if e != nil {
		return nil, ErrInvalid
	}
	return &Keys{ed25519.NewKeyFromSeed(b[:ed25519.SeedSize]), d}, nil
}
