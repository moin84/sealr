package invitation

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/moin84/sealr/backend/internal/apperr"
	"github.com/moin84/sealr/backend/internal/auth"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/store"
)

var errInvalidCode = apperr.NotFound("invalid or expired invitation code")

// List returns pending invitations: all of them for the super admin,
// otherwise only those the caller sent.
func (s *Service) List(ctx context.Context, user dbq.User) ([]View, error) {
	rows, err := s.store.ListPendingInvitations(ctx)
	if err != nil {
		return nil, err
	}
	var visible []dbq.ListPendingInvitationsRow
	var ids []uuid.UUID
	for _, r := range rows {
		if user.IsSuperAdmin || r.InvitedBy == user.ID {
			visible = append(visible, r)
			ids = append(ids, r.ID)
		}
	}
	grants, err := s.grantViews(ctx, s.store.Queries, ids)
	if err != nil {
		return nil, err
	}
	out := make([]View, len(visible))
	for i, r := range visible {
		out[i] = View{ID: r.ID, Email: r.Email, Grants: grants[r.ID], InvitedBy: r.InvitedBy, InviterName: r.InviterName, CreatedAt: r.CreatedAt, ExpiresAt: r.ExpiresAt}
	}
	return out, nil
}

// Revoke cancels a pending invitation. Its sender or the super admin only.
func (s *Service) Revoke(ctx context.Context, user dbq.User, id uuid.UUID) error {
	inv, err := s.store.GetInvitationByID(ctx, id)
	if err != nil || (!user.IsSuperAdmin && inv.InvitedBy != user.ID) {
		return apperr.NotFound("invitation not found")
	}
	if err := s.store.RevokeInvitation(ctx, id); err != nil {
		return err
	}
	s.audit.RecordBy(ctx, user, "invitation.revoke", inv.Email)
	return nil
}

// Lookup shows who an invitation code is for, before the account is created.
func (s *Service) Lookup(ctx context.Context, code string) (View, error) {
	inv, err := s.store.GetPendingInvitationByCodeHash(ctx, hashCode(code))
	if store.IsNoRows(err) {
		return View{}, errInvalidCode
	}
	if err != nil {
		return View{}, err
	}
	grants, err := s.grantViews(ctx, s.store.Queries, []uuid.UUID{inv.ID})
	if err != nil {
		return View{}, err
	}
	return View{ID: inv.ID, Email: inv.Email, Grants: grants[inv.ID], ExpiresAt: inv.ExpiresAt}, nil
}

func hashCode(code string) []byte { return auth.HashToken(strings.TrimSpace(code)) }
