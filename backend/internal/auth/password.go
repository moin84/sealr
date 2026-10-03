// Package auth provides password hashing and opaque token helpers.
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argonKeyLen = 32
	saltLen     = 16

	// OWASP minimum for Argon2id: m=19MiB, t=2, p=1.
	minMemoryKiB  = 19 * 1024
	minIterations = 2
)

// Params are the Argon2id cost settings for new hashes. Existing hashes keep
// verifying after a change, because each hash records its own parameters.
type Params struct {
	MemoryKiB   uint32
	Iterations  uint32
	Parallelism uint8
}

// DefaultParams sit above the OWASP minimum.
var DefaultParams = Params{MemoryKiB: 64 * 1024, Iterations: 3, Parallelism: 4}

func (p Params) Validate() error {
	if p.MemoryKiB < minMemoryKiB || p.Iterations < minIterations || p.Parallelism < 1 {
		return fmt.Errorf("argon2 parameters below the OWASP minimum (memory %d KiB, iterations %d, parallelism 1)",
			minMemoryKiB, minIterations)
	}
	return nil
}

var ErrInvalidHash = errors.New("auth: invalid password hash")

// Hasher hashes and verifies passwords with fixed Argon2id parameters.
type Hasher struct {
	params Params
	// dummy is verified against when a login names an unknown user, so that
	// response time does not reveal which emails exist.
	dummy string
}

func NewHasher(p Params) (*Hasher, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	h := &Hasher{params: p}
	dummy, err := h.Hash("sealr-dummy-password-for-timing")
	if err != nil {
		return nil, err
	}
	h.dummy = dummy
	return h, nil
}

// Hash returns a PHC-formatted Argon2id hash.
func (h *Hasher) Hash(password string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	p := h.params
	key := argon2.IDKey([]byte(password), salt, p.Iterations, p.MemoryKiB, p.Parallelism, argonKeyLen)
	b64 := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.MemoryKiB, p.Iterations, p.Parallelism, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// Burn spends the same work as a real check, for unknown or locked users.
func (h *Hasher) Burn(password string) { _, _ = VerifyPassword(password, h.dummy) }

// VerifyPassword checks password against a PHC Argon2id hash in constant time.
func VerifyPassword(password, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, ErrInvalidHash
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, ErrInvalidHash
	}
	var m uint32
	var t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false, ErrInvalidHash
	}
	b64 := base64.RawStdEncoding
	salt, err := b64.DecodeString(parts[4])
	if err != nil {
		return false, ErrInvalidHash
	}
	want, err := b64.DecodeString(parts[5])
	if err != nil {
		return false, ErrInvalidHash
	}
	got := argon2.IDKey([]byte(password), salt, t, m, p, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
