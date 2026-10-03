// Package domain holds the small value types shared across services.
package domain

// Role is a user's permission level on one project.
type Role string

const (
	RoleViewer Role = "viewer"
	RoleEditor Role = "editor"
	RoleAdmin  Role = "admin"
)

var roleRank = map[Role]int{RoleViewer: 1, RoleEditor: 2, RoleAdmin: 3}

func (r Role) Valid() bool { return roleRank[r] > 0 }

// AtLeast reports whether r grants every permission of min.
func (r Role) AtLeast(min Role) bool { return roleRank[r] >= roleRank[min] }
