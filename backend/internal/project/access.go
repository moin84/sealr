package project

import (
	"context"

	"github.com/moin84/sealr/backend/internal/apperr"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/domain"
	"github.com/moin84/sealr/backend/internal/store"
)

var errNotFound = apperr.NotFound("project not found")

// Access is a caller's resolved permission on one project.
type Access struct {
	Project dbq.Project
	Role    domain.Role
}

// Authorize loads a project and checks the caller has at least min. The
// super admin is admin everywhere. Non-members get "not found" so project
// slugs are not disclosed.
func (s *Service) Authorize(ctx context.Context, user dbq.User, slug string, min domain.Role) (Access, error) {
	p, err := s.store.GetProjectBySlug(ctx, slug)
	if store.IsNoRows(err) {
		return Access{}, errNotFound
	}
	if err != nil {
		return Access{}, err
	}
	role := domain.RoleAdmin
	if !user.IsSuperAdmin {
		r, err := s.store.GetMemberRole(ctx, dbq.GetMemberRoleParams{ProjectID: p.ID, UserID: user.ID})
		if store.IsNoRows(err) {
			return Access{}, errNotFound
		}
		if err != nil {
			return Access{}, err
		}
		role = domain.Role(r)
	}
	if !role.AtLeast(min) {
		return Access{}, apperr.ErrForbidden
	}
	return Access{Project: p, Role: role}, nil
}
