package identity

import (
	"context"

	"github.com/moin84/sealr/backend/internal/apperr"
	"github.com/moin84/sealr/backend/internal/db/dbq"
)

type Profile struct {
	User             dbq.User
	OrganizationName string
	CanInvite        bool
}

// Me describes the caller. Anyone who administers a project may invite.
func (s *Service) Me(ctx context.Context, user dbq.User) (Profile, error) {
	org, err := s.store.GetOrganization(ctx)
	if err != nil {
		return Profile{}, err
	}
	canInvite, err := s.isAnyAdmin(ctx, user)
	if err != nil {
		return Profile{}, err
	}
	return Profile{User: user, OrganizationName: org.Name, CanInvite: canInvite}, nil
}

// ListUsers is visible to the super admin and project admins (to add
// existing users to their projects).
func (s *Service) ListUsers(ctx context.Context, user dbq.User) ([]dbq.User, error) {
	ok, err := s.isAnyAdmin(ctx, user)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, apperr.ErrForbidden
	}
	return s.store.ListUsers(ctx)
}

func (s *Service) isAnyAdmin(ctx context.Context, user dbq.User) (bool, error) {
	if user.IsSuperAdmin {
		return true, nil
	}
	return s.store.IsAnyProjectAdmin(ctx, user.ID)
}
