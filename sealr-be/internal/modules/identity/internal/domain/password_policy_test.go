package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestValidatePasswordRejectsWeak(t *testing.T) {
	for name, pw := range map[string][]byte{
		"short":        []byte("short"),
		"blank":        []byte(strings.Repeat(" ", 20)),
		"too long":     []byte(strings.Repeat("a", MaxPasswordBytes+1)),
		"invalid utf8": append([]byte{0xff, 0xfe}, []byte("aaaaaaaaaaaa")...),
	} {
		if err := ValidatePassword(pw); !errors.Is(err, ErrWeakPassword) {
			t.Errorf("%s: got %v, want ErrWeakPassword", name, err)
		}
	}
}

func TestValidatePasswordAcceptsStrong(t *testing.T) {
	if err := ValidatePassword([]byte("a good long passphrase")); err != nil {
		t.Fatal(err)
	}
}
