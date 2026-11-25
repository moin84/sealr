package domain

import "testing"

func TestNewSuperAdminRequiresEmailAndHash(t *testing.T) {
	if _, err := NewSuperAdmin("", "hash"); err == nil {
		t.Error("accepted empty email")
	}
	if _, err := NewSuperAdmin("a@b.co", ""); err == nil {
		t.Error("accepted empty hash")
	}
}

func TestUserChangeEmail(t *testing.T) {
	u, err := NewSuperAdmin("a@b.co", "hash")
	if err != nil {
		t.Fatal(err)
	}
	if u.ChangeEmail("a@b.co") {
		t.Error("same email reported as changed")
	}
	if !u.ChangeEmail("c@d.co") || u.Email != "c@d.co" {
		t.Error("email not changed")
	}
}
