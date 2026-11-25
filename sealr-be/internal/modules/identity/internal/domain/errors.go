package domain

import "errors"

var (
	ErrInvalidEmail       = errors.New("invalid email address")
	ErrWeakPassword       = errors.New("password does not meet the policy")
	ErrPasswordUnchanged  = errors.New("the new password must differ from the current one")
	ErrEmailTaken         = errors.New("email is already in use")
	ErrSuperAdminExists   = errors.New("a super admin already exists")
	ErrSuperAdminNotFound = errors.New("no super admin exists")
)
