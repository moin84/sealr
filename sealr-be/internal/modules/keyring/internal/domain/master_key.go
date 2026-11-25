package domain

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
)

// MasterKeySize is the master key length in bytes (256 bits).
const MasterKeySize = 32

const masterKeyPrefix = "sealr-mk-v1:"

// MasterKey is the operator-held key. Call Destroy when done with it.
type MasterKey []byte

// GenerateMasterKey returns a new random master key.
func GenerateMasterKey() (MasterKey, error) {
	k := make(MasterKey, MasterKeySize)
	if _, err := rand.Read(k); err != nil {
		return nil, fmt.Errorf("generate master key: %w", err)
	}
	return k, nil
}

// ParseMasterKey decodes the textual form produced by Encode. Surrounding
// whitespace is ignored.
func ParseMasterKey(text []byte) (MasterKey, error) {
	s := strings.TrimSpace(string(text))
	encoded, ok := strings.CutPrefix(s, masterKeyPrefix)
	if !ok {
		return nil, fmt.Errorf("%w: expected prefix %q", ErrInvalidMasterKey, masterKeyPrefix)
	}
	raw, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("%w: not valid base64url", ErrInvalidMasterKey)
	}
	if len(raw) != MasterKeySize {
		clear(raw)
		return nil, fmt.Errorf("%w: expected %d bytes, got %d", ErrInvalidMasterKey, MasterKeySize, len(raw))
	}
	return MasterKey(raw), nil
}

// Encode returns the textual form, e.g. "sealr-mk-v1:<base64url>".
func (k MasterKey) Encode() string {
	return masterKeyPrefix + base64.RawURLEncoding.EncodeToString(k)
}

// Destroy overwrites the key bytes in memory.
func (k MasterKey) Destroy() { clear(k) }

// String hides the key from accidental logging via %v / %s.
func (k MasterKey) String() string { return "MasterKey(REDACTED)" }

// GoString hides the key from %#v.
func (k MasterKey) GoString() string { return k.String() }
