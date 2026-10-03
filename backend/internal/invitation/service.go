// Package invitation lets admins invite people by email. One invitation can
// grant roles on several projects; accepting it creates the account.
package invitation

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/moin84/sealr/backend/internal/audit"
	"github.com/moin84/sealr/backend/internal/auth"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/domain"
	"github.com/moin84/sealr/backend/internal/project"
	"github.com/moin84/sealr/backend/internal/store"
)

const (
	codePrefix = "sealr_inv_"
	codeBytes  = 20 // 160 bits
)

// Authorizer resolves a caller's role on a project.
type Authorizer interface {
	Authorize(ctx context.Context, user dbq.User, slug string, min domain.Role) (project.Access, error)
}

type Service struct {
	store  *store.Store
	access Authorizer
	audit  *audit.Recorder
	hasher *auth.Hasher
	ttl    time.Duration
}

func New(st *store.Store, access Authorizer, rec *audit.Recorder, hasher *auth.Hasher, ttl time.Duration) *Service {
	return &Service{store: st, access: access, audit: rec, hasher: hasher, ttl: ttl}
}

// Grant is a role on one project, requested by slug.
type Grant struct {
	ProjectSlug string
	Role        domain.Role
}

// GrantView is a grant with the project's display name.
type GrantView struct {
	ProjectSlug string
	ProjectName string
	Role        domain.Role
}

// View is a pending invitation as shown to admins.
type View struct {
	ID          uuid.UUID
	Email       string
	Grants      []GrantView
	InvitedBy   uuid.UUID
	InviterName string
	CreatedAt   time.Time
	ExpiresAt   time.Time
}

func (s *Service) grantViews(ctx context.Context, q *dbq.Queries, ids []uuid.UUID) (map[uuid.UUID][]GrantView, error) {
	rows, err := q.ListGrantsForInvitations(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID][]GrantView, len(ids))
	for _, id := range ids {
		out[id] = []GrantView{}
	}
	for _, g := range rows {
		out[g.InvitationID] = append(out[g.InvitationID], GrantView{ProjectSlug: g.Slug, ProjectName: g.Name, Role: domain.Role(g.Role)})
	}
	return out, nil
}
