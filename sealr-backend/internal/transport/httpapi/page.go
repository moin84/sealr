package httpapi

import "sealr/backend/protocol/web"

// Explicitly select the fields sent to the rendering service. Session tokens
// travel only in cookies and internal account IDs stay in the application.
type pageUser struct {
	Name, Email string
	SuperAdmin  bool
}

type pageProject struct {
	Name, Slug, Role, Status string
	MemberCount              int
}

type pageMember struct {
	UserID, Name, Email, Role, IdentityID string
	Self                                  bool
}

type pageKeyMember struct{ IdentityID, Name, Email, Role string }

type pageInvitation struct {
	Email, Role, Link string
}

type pageSecretAccessRequest struct {
	IdentityID, Name, Email, Role, RequestedAt string
}

type pageData struct {
	View, CSRF, Error, Notice string
	User                      *pageUser
	Projects                  []pageProject
	ProjectName, ProjectSlug  string
	ProjectRole               string
	HasSecretHistory          bool
	HasSecretKeyGrant         bool
	Members                   []pageMember
	KeyMembers                []pageKeyMember
	SecretAccessRequests      []pageSecretAccessRequest
	AccessRequestPending      bool
	CanGrantSecrets           bool
	Invitations               []pageInvitation
	CanInvite                 bool
	CanWriteSecrets           bool
	CanRemoveMembers          bool
	InitialInvitation         *pageInvitation
	CanCreateProject          bool
	Invite                    *web.InviteInfo
	Join                      bool
	Title                     string
}

func pageAccount(u web.User) *pageUser {
	return &pageUser{Name: u.Name, Email: u.Email, SuperAdmin: u.Role == web.RoleSuperAdmin}
}
