package invitation

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/moin84/sealr/backend/internal/apperr"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/store"
)

// Accept creates the invited user's account (the email comes from the
// invitation; only a name and password are asked) and grants its roles.
// The invitation row is locked so a code can be used only once.
func (s *Service) Accept(ctx context.Context, code, name, password string) (dbq.User, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return dbq.User{}, apperr.Invalid("name is required")
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return dbq.User{}, err
	}
	var user dbq.User
	var inv dbq.Invitation
	err = s.store.InTx(ctx, func(q *dbq.Queries) error {
		inv, err = q.LockPendingInvitationByCodeHash(ctx, hashCode(code))
		if store.IsNoRows(err) {
			return errInvalidCode
		}
		if err != nil {
			return err
		}
		user, err = q.CreateUser(ctx, dbq.CreateUserParams{ID: uuid.New(), Email: inv.Email, Name: name, PasswordHash: hash})
		if store.IsUniqueViolation(err) {
			return apperr.Conflict("an account with this email already exists; log in instead")
		}
		if err != nil {
			return err
		}
		if err := grantMemberships(ctx, q, inv, user); err != nil {
			return err
		}
		return q.MarkInvitationAccepted(ctx, dbq.MarkInvitationAcceptedParams{ID: inv.ID, AcceptedUserID: &user.ID})
	})
	if err != nil {
		return dbq.User{}, err
	}
	s.audit.RecordBy(ctx, user, "invitation.accept", inv.Email)
	return user, nil
}

func grantMemberships(ctx context.Context, q *dbq.Queries, inv dbq.Invitation, user dbq.User) error {
	grants, err := q.ListGrantsForInvitations(ctx, []uuid.UUID{inv.ID})
	if err != nil {
		return err
	}
	for _, g := range grants {
		err := q.UpsertMember(ctx, dbq.UpsertMemberParams{ProjectID: g.ProjectID, UserID: user.ID, Role: g.Role, AddedBy: &inv.InvitedBy})
		if err != nil {
			return err
		}
	}
	return nil
}
