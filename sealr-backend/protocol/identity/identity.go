// Package identity defines public identity encoding and signature verification.
package identity

import (
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"strings"

	"filippo.io/age"
)

var ErrInvalid = errors.New("invalid public identity")

func Format(key ed25519.PublicKey, recipient *age.X25519Recipient) string {
	return hex.EncodeToString(key) + "." + recipient.String()
}

func Parse(id string) (ed25519.PublicKey, *age.X25519Recipient, error) {
	a, b, ok := strings.Cut(id, ".")
	if !ok || len(a) != 64 || id != strings.ToLower(id) {
		return nil, nil, ErrInvalid
	}
	key, e := hex.DecodeString(a)
	if e != nil {
		return nil, nil, ErrInvalid
	}
	r, e := age.ParseX25519Recipient(b)
	if e != nil || r.String() != b {
		return nil, nil, ErrInvalid
	}
	return key, r, nil
}

func Verify(id string, data, sig []byte) bool {
	p, _, err := Parse(id)
	return err == nil && ed25519.Verify(p, data, sig)
}
