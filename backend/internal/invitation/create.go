package invitation

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/moin84/sealr/backend/internal/apperr"
	"github.com/moin84/sealr/backend/internal/auth"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/domain"
	"github.com/moin84/sealr/backend/internal/identity"
	"github.com/moin84/sealr/backend/internal/store"
)

// Created is a new invitation plus its one-time code. Only the code's hash
// is stored, so this is the only time it can be shown.
type Created struct {
	Code       string
	Invitation View
}

type resolvedGrant struct {
	projectID uuid.UUID
	role      domain.Role
}

// Create invites email. The super admin may grant roles on any projects (or
// none); a project admin must grant at least one, on projects they administer.
func (s *Service) Create(ctx context.Context, user dbq.User, email string, grants []Grant) (Created, error) {
	email, err := identity.NormalizeEmail(email)
	if err != nil {
		return Created{}, err
	}
	resolved, err := s.resolveGrants(ctx, user, grants)
	if err != nil {
		return Created{}, err
	}
	if err := s.ensureNoAccount(ctx, email); err != nil {
		return Created{}, err
	}
	code, codeHash, err := auth.NewToken(codePrefix, codeBytes)
	if err != nil {
		return Created{}, err
	}

	var view View
	err = s.store.InTx(ctx, func(q *dbq.Queries) error {
		inv, err := q.CreateInvitation(ctx, dbq.CreateInvitationParams{
			ID: uuid.New(), Email: email, CodeHash: codeHash, InvitedBy: user.ID, ExpiresAt: time.Now().Add(s.ttl),
		})
		if err != nil {
			return err
		}
		for _, g := range resolved {
			if err := q.AddInvitationGrant(ctx, dbq.AddInvitationGrantParams{InvitationID: inv.ID, ProjectID: g.projectID, Role: string(g.role)}); err != nil {
				return err
			}
		}
		views, err := s.grantViews(ctx, q, []uuid.UUID{inv.ID})
		view = View{ID: inv.ID, Email: inv.Email, Grants: views[inv.ID], InvitedBy: user.ID, InviterName: user.Name, CreatedAt: inv.CreatedAt, ExpiresAt: inv.ExpiresAt}
		return err
	})
	if err != nil {
		return Created{}, err
	}
	s.audit.RecordBy(ctx, user, "invitation.create", email)
	return Created{Code: code, Invitation: view}, nil
}

func (s *Service) resolveGrants(ctx context.Context, user dbq.User, grants []Grant) ([]resolvedGrant, error) {
	if !user.IsSuperAdmin && len(grants) == 0 {
		return nil, apperr.Invalid("choose at least one project for this invitation")
	}
	seen := map[string]bool{}
	out := make([]resolvedGrant, 0, len(grants))
	for _, g := range grants {
		if !g.Role.Valid() {
			return nil, apperr.Invalid("invalid role %q", g.Role)
		}
		if seen[g.ProjectSlug] {
			return nil, apperr.Invalid("project %q is listed twice", g.ProjectSlug)
		}
		seen[g.ProjectSlug] = true
		a, err := s.access.Authorize(ctx, user, g.ProjectSlug, domain.RoleAdmin)
		if err != nil {
			return nil, err
		}
		out = append(out, resolvedGrant{a.Project.ID, g.Role})
	}
	return out, nil
}

func (s *Service) ensureNoAccount(ctx context.Context, email string) error {
	_, err := s.store.GetUserByEmail(ctx, email)
	switch {
	case err == nil:
		return apperr.Conflict("a user with this email already exists; add them from the project's members page")
	case store.IsNoRows(err):
		return nil
	default:
		return err
	}
}
