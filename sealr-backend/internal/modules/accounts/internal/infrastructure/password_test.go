package accounts

import (
	"sealr/backend/internal/modules/accounts/internal/domain"
	"strings"
	"testing"
)

func TestPasswordHashing(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("unexpected encoding %q", hash)
	}
	ok, err := VerifyPassword("correct horse battery staple", hash)
	if err != nil || !ok {
		t.Fatalf("valid password rejected: %v %v", ok, err)
	}
	ok, err = VerifyPassword("wrong password", hash)
	if err != nil || ok {
		t.Fatalf("wrong password accepted: %v %v", ok, err)
	}
	for _, bad := range []string{"", "short", strings.Repeat("x", 1025)} {
		if _, err := HashPassword(bad); err == nil {
			t.Fatalf("accepted invalid password length %d", len(bad))
		}
	}
	for _, malformed := range []string{"", "plain", "$argon2id$v=19$m=999999999,t=1,p=1$AAAA$AAAA", "$bcrypt$x$y"} {
		if _, err := VerifyPassword("value", malformed); err == nil {
			t.Fatalf("accepted malformed hash %q", malformed)
		}
	}
}

func TestNormalization(t *testing.T) {
	email, err := domain.NormalizeEmail("  Alice@Example.COM ")
	if err != nil || email != "alice@example.com" {
		t.Fatalf("email %q %v", email, err)
	}
	for _, bad := range []string{"", "alice", "Alice <alice@example.com>", "a@b\nc"} {
		if _, err := domain.NormalizeEmail(bad); err == nil {
			t.Fatalf("accepted email %q", bad)
		}
	}
	if name, err := domain.NormalizeName("  Alice  "); err != nil || name != "Alice" {
		t.Fatalf("name %q %v", name, err)
	}
	for _, bad := range []string{"", strings.Repeat("x", 101), "a\nb"} {
		if _, err := domain.NormalizeName(bad); err == nil {
			t.Fatalf("accepted name %q", bad)
		}
	}
}

func TestSessionToken(t *testing.T) {
	raw, hash, err := NewSessionToken()
	if err != nil || raw == "" || len(hash) != 32 {
		t.Fatalf("token %q %d %v", raw, len(hash), err)
	}
	if string(HashToken(raw)) != string(hash) {
		t.Fatal("token hashes differ")
	}
}
