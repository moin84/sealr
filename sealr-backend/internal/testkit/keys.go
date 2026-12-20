// Package testkit creates ephemeral identities and encrypted fixtures for backend tests.
package testkit

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"

	"filippo.io/age"

	"sealr/backend/protocol/identity"
)

type Keys struct {
	signing   ed25519.PrivateKey
	recipient *age.X25519Recipient
}

func Generate() (*Keys, error) {
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	target, err := age.GenerateX25519Identity()
	if err != nil {
		return nil, err
	}
	return &Keys{key, target.Recipient()}, nil
}
func (k *Keys) ID() string {
	return identity.Format(k.signing.Public().(ed25519.PublicKey), k.recipient)
}
func (k *Keys) Sign(data []byte) []byte { return ed25519.Sign(k.signing, data) }

func Encrypt(data []byte, keys ...*Keys) ([]byte, error) {
	var out bytes.Buffer
	recipients := make([]age.Recipient, len(keys))
	for i, k := range keys {
		recipients[i] = k.recipient
	}
	w, err := age.Encrypt(&out, recipients...)
	if err != nil {
		return nil, err
	}
	if _, err = w.Write(data); err != nil {
		return nil, err
	}
	if err = w.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
