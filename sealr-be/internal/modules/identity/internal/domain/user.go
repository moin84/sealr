package domain

import (
	"errors"
	"time"
)

// User is an account. Only the super admin exists for now; roles arrive with RBAC.
type User struct {
	ID           string
	Email        Email
	PasswordHash string
	SuperAdmin   bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// NewSuperAdmin builds a not-yet-persisted super admin.
func NewSuperAdmin(email Email, passwordHash string) (*User, error) {
	if email == "" || passwordHash == "" {
		return nil, errors.New("super admin needs an email and a password hash")
	}
	return &User{Email: email, PasswordHash: passwordHash, SuperAdmin: true}, nil
}

// ChangeEmail sets a new email and reports whether it differed.
func (u *User) ChangeEmail(e Email) bool {
	if u.Email == e {
		return false
	}
	u.Email = e
	return true
}

// ChangePasswordHash replaces the stored hash.
func (u *User) ChangePasswordHash(hash string) { u.PasswordHash = hash }
