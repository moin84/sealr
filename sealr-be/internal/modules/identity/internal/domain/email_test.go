package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestParseEmailNormalises(t *testing.T) {
	for in, want := range map[string]Email{
		"Admin@Example.com": "admin@example.com",
		" a.b@c.io ":        "a.b@c.io",
	} {
		if got, err := ParseEmail(in); err != nil || got != want {
			t.Errorf("ParseEmail(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
}

func TestParseEmailRejectsInvalid(t *testing.T) {
	for _, in := range []string{"", "nope", "a@b", "Name <a@b.com>", "a@b.com, c@d.com", strings.Repeat("a", 250) + "@b.com"} {
		if _, err := ParseEmail(in); !errors.Is(err, ErrInvalidEmail) {
			t.Errorf("ParseEmail(%q) = %v, want ErrInvalidEmail", in, err)
		}
	}
}
