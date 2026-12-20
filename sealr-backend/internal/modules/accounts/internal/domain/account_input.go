package domain

import (
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"

	"sealr/backend/protocol/web"
)

const (
	maxNameRunes  = 100
	maxEmailBytes = 254
)

func NormalizeName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if !utf8.ValidString(name) || utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > maxNameRunes {
		return "", web.ErrInvalid
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return "", web.ErrInvalid
		}
	}
	return name, nil
}

func NormalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if len(email) < 3 || len(email) > maxEmailBytes || strings.ContainsAny(email, "\r\n") {
		return "", web.ErrInvalid
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Name != "" || !strings.EqualFold(addr.Address, email) {
		return "", web.ErrInvalid
	}
	return email, nil
}
