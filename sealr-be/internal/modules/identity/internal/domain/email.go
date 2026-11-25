package domain

import (
	"fmt"
	"net/mail"
	"strings"
)

const maxEmailLength = 254 // RFC 5321 path limit

// Email is a validated, lower-cased bare email address.
type Email string

// ParseEmail validates s as a bare address (no display name) and normalises it.
func ParseEmail(s string) (Email, error) {
	s = strings.TrimSpace(s)
	switch {
	case s == "":
		return "", fmt.Errorf("%w: email is required", ErrInvalidEmail)
	case len(s) > maxEmailLength:
		return "", fmt.Errorf("%w: longer than %d characters", ErrInvalidEmail, maxEmailLength)
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Name != "" || addr.Address != s {
		return "", fmt.Errorf("%w: %q", ErrInvalidEmail, s)
	}
	domain := s[strings.LastIndexByte(s, '@')+1:]
	if !strings.Contains(domain, ".") {
		return "", fmt.Errorf("%w: %q has no top-level domain", ErrInvalidEmail, s)
	}
	return Email(strings.ToLower(s)), nil
}

func (e Email) String() string { return string(e) }
