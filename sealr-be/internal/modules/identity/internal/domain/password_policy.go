package domain

import (
	"bytes"
	"fmt"
	"unicode/utf8"
)

const (
	MinPasswordLength = 12   // characters
	MaxPasswordBytes  = 1024 // bounds the hashing work a caller can force
)

// ValidatePassword enforces the password policy.
func ValidatePassword(pw []byte) error {
	switch {
	case !utf8.Valid(pw):
		return fmt.Errorf("%w: must be valid UTF-8", ErrWeakPassword)
	case len(pw) > MaxPasswordBytes:
		return fmt.Errorf("%w: must be at most %d bytes", ErrWeakPassword, MaxPasswordBytes)
	case utf8.RuneCount(pw) < MinPasswordLength:
		return fmt.Errorf("%w: must be at least %d characters", ErrWeakPassword, MinPasswordLength)
	case len(bytes.TrimSpace(pw)) == 0:
		return fmt.Errorf("%w: must not be blank", ErrWeakPassword)
	}
	return nil
}
