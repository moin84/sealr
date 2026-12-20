// Package web defines the shared account, session and workspace contracts used
// by the browser onboarding flow. It contains no persistence or transport code.
package web

import (
	"errors"
	"time"
)

const (
	RoleSuperAdmin = "super_admin"
	RoleUser       = "user"

	ProjectAdmin  = "admin"
	ProjectEditor = "editor"
	ProjectViewer = "viewer"
)

var (
	ErrInvalid             = errors.New("invalid input")
	ErrUnauthorized        = errors.New("authentication required")
	ErrForbidden           = errors.New("forbidden")
	ErrNotFound            = errors.New("not found")
	ErrConflict            = errors.New("conflict")
	ErrEmailExists         = errors.New("email already registered")
	ErrSetupClosed         = errors.New("setup already complete")
	ErrMasterKey           = errors.New("invalid master key")
	ErrNotConfigured       = errors.New("setup is not configured")
	ErrInvalidCurrent      = errors.New("invalid current password")
	ErrProjectCreateDenied = errors.New("only super admins can create projects")
	ErrLastAdmin           = errors.New("project must keep at least one admin")
)

type User struct {
	ID, Name, Email, Role string
}

// Auth contains the raw session token once, when a session is created. Only
// the token hash is persisted.
type Auth struct {
	Token, CSRF string
	User        User
}

type ProjectSummary struct {
	ID, Name, Slug, Role, Status string
	MemberCount                  int
	MemberIDs                    []string
}

type Member struct {
	UserID, Name, Email, Role, IdentityID string
}

type Invitation struct {
	ID, Email, Role, Code string
}

type SecretAccessRequest struct {
	UserID, IdentityID, Name, Email, Role string
	RequestedAt                           time.Time
}

type Project struct {
	ID, Name, Slug, Role string
	Members              []Member
	KeyMembers           []Member
	Invitations          []Invitation
	SecretAccessRequests []SecretAccessRequest
	AccessRequestPending bool
	HasSecretHistory     bool
	HasSecretKeyGrant    bool
}

type InviteInfo struct {
	Code, Email, Role, ProjectName, ProjectSlug string
	ExistingUser                                bool
}

type OpaqueRegistrationStart struct {
	Email, Name, MasterKey, InviteCode string
	Request                            []byte
}

type OpaqueRegistrationChallenge struct {
	AccountID string
	Response  []byte
}

type OpaqueRegistrationFinish struct {
	AccountID, Email, Name, MasterKey, InviteCode, IdentityID string
	Record, EncryptedIdentity                                 []byte
}

type OpaqueLoginStart struct {
	Email   string
	Request []byte
}

type OpaqueLoginChallenge struct {
	Token    string
	Response []byte
}

type OpaqueLoginFinish struct {
	Token   string
	Request []byte
}

type OpaqueLoginResult struct {
	User              User
	IdentityID, CSRF  string
	EncryptedIdentity []byte
}

type OpaqueRegistrationResult struct{ User User }

type PasswordChangeStart struct {
	CurrentLoginRequest    []byte
	NewRegistrationRequest []byte
}

type PasswordChangeChallenge struct {
	LoginToken           string
	LoginResponse        []byte
	RegistrationResponse []byte
}

type PasswordChangeFinish struct {
	LoginToken         string
	LoginFinishRequest []byte
	RegistrationRecord []byte
	EncryptedIdentity  []byte
}

func ProjectRole(role string) bool {
	return role == ProjectAdmin || role == ProjectEditor || role == ProjectViewer
}
