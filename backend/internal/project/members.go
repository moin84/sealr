package project

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/moin84/sealr/backend/internal/apperr"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/domain"
	"github.com/moin84/sealr/backend/internal/store"
)

// Member is one user's membership in a project.
type Member = dbq.GetMemberRow

func (s *Service) ListMembers(ctx context.Context, user dbq.User, slug string) ([]dbq.ListMembersRow, error) {
	a, err := s.Authorize(ctx, user, slug, domain.RoleViewer)
	if err != nil {
		return nil, err
	}
	return s.store.ListMembers(ctx, a.Project.ID)
}

// AddMember gives an existing user a role on the project. Project admins only.
func (s *Service) AddMember(ctx context.Context, user dbq.User, slug string, userID uuid.UUID, role domain.Role) (Member, error) {
	a, err := s.Authorize(ctx, user, slug, domain.RoleAdmin)
	if err != nil {
		return Member{}, err
	}
	target, err := s.store.GetUserByID(ctx, userID)
	if store.IsNoRows(err) {
		return Member{}, apperr.NotFound("user not found")
	}
	if err != nil {
		return Member{}, err
	}
	if target.IsSuperAdmin {
		return Member{}, apperr.Invalid("the super admin already has full access to every project")
	}
	err = s.store.InsertMember(ctx, dbq.InsertMemberParams{ProjectID: a.Project.ID, UserID: target.ID, Role: string(role), AddedBy: &user.ID})
	if store.IsUniqueViolation(err) {
		return Member{}, apperr.Conflict("%s is already a member", target.Name)
	}
	if err != nil {
		return Member{}, err
	}
	s.audit.RecordBy(ctx, user, "member.add", fmt.Sprintf("%s:%s:%s", slug, target.Email, role))
	return s.store.GetMember(ctx, dbq.GetMemberParams{ProjectID: a.Project.ID, UserID: target.ID})
}

// UpdateMemberRole changes a member's role, keeping at least one admin.
func (s *Service) UpdateMemberRole(ctx context.Context, user dbq.User, slug string, userID uuid.UUID, role domain.Role) (Member, error) {
	a, err := s.changeMember(ctx, user, slug, userID, &role)
	if err != nil {
		return Member{}, err
	}
	m, err := s.store.GetMember(ctx, dbq.GetMemberParams{ProjectID: a.Project.ID, UserID: userID})
	if err != nil {
		return Member{}, err
	}
	s.audit.RecordBy(ctx, user, "member.role", fmt.Sprintf("%s:%s:%s", slug, m.User.Email, role))
	return m, nil
}

// RemoveMember removes a member, keeping at least one admin.
func (s *Service) RemoveMember(ctx context.Context, user dbq.User, slug string, userID uuid.UUID) error {
	if _, err := s.changeMember(ctx, user, slug, userID, nil); err != nil {
		return err
	}
	s.audit.RecordBy(ctx, user, "member.remove", fmt.Sprintf("%s:%s", slug, userID))
	return nil
}

// changeMember sets (or, with a nil role, removes) a membership. Admin rows
// are locked so two concurrent demotions cannot leave a project adminless.
func (s *Service) changeMember(ctx context.Context, user dbq.User, slug string, userID uuid.UUID, role *domain.Role) (Access, error) {
	a, err := s.Authorize(ctx, user, slug, domain.RoleAdmin)
	if err != nil {
		return a, err
	}
	return a, s.store.InTx(ctx, func(q *dbq.Queries) error {
		admins, err := q.LockProjectAdmins(ctx, a.Project.ID)
		if err != nil {
			return err
		}
		current, err := q.GetMemberRole(ctx, dbq.GetMemberRoleParams{ProjectID: a.Project.ID, UserID: userID})
		if store.IsNoRows(err) {
			return apperr.NotFound("member not found")
		}
		if err != nil {
			return err
		}
		losingAdmin := domain.Role(current) == domain.RoleAdmin && (role == nil || *role != domain.RoleAdmin)
		if losingAdmin && len(admins) <= 1 {
			return apperr.Conflict("a project must keep at least one admin; make someone else admin first")
		}
		if role == nil {
			return q.RemoveMember(ctx, dbq.RemoveMemberParams{ProjectID: a.Project.ID, UserID: userID})
		}
		return q.UpdateMemberRole(ctx, dbq.UpdateMemberRoleParams{ProjectID: a.Project.ID, UserID: userID, Role: string(*role)})
	})
}
