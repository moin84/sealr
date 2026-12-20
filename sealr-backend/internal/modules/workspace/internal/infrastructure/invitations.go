package workspace

import (
	"context"
	"database/sql"
	"errors"
	"sealr/backend/protocol/web"
)

func FindInvitation(ctx context.Context, db *sql.DB, code string) (web.InviteInfo, error) {
	var info web.InviteInfo
	err := db.QueryRowContext(ctx, `SELECT i.code,i.email,i.role,p.name,p.slug
  FROM web_invitations i JOIN web_projects p ON p.id=i.project_id
  WHERE i.code=$1 AND i.accepted_at IS NULL AND p.archived_at IS NULL`, code).
		Scan(&info.Code, &info.Email, &info.Role, &info.ProjectName, &info.ProjectSlug)
	if errors.Is(err, sql.ErrNoRows) {
		return web.InviteInfo{}, web.ErrNotFound
	}
	return info, err
}

func (s Store) CreateInvitation(ctx context.Context, slug, invitedBy, email, role string) (web.Invitation, error) {
	if !web.ProjectRole(role) {
		return web.Invitation{}, web.ErrInvalid
	}
	id, err := s.projectID(ctx, slug)
	if err != nil {
		return web.Invitation{}, err
	}
	memberRole, err := s.memberRole(ctx, id, invitedBy)
	if err != nil {
		return web.Invitation{}, err
	}
	if memberRole != web.ProjectAdmin {
		return web.Invitation{}, web.ErrForbidden
	}
	var pending bool
	if err := s.tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM web_invitations
  WHERE project_id=$1 AND email=$2 AND accepted_at IS NULL)`, id, email).Scan(&pending); err != nil {
		return web.Invitation{}, err
	}
	if pending {
		return web.Invitation{}, web.ErrConflict
	}
	return s.insertInvitation(ctx, id, invitedBy, email, role, false)
}

func (s Store) createInitialAdminInvitation(ctx context.Context, projectID, createdBy, email string) (web.Invitation, error) {
	return s.insertInvitation(ctx, projectID, createdBy, email, web.ProjectAdmin, true)
}

func (s Store) PendingInitialAdmin(ctx context.Context, slug string) (*web.Invitation, error) {
	var invitation web.Invitation
	err := s.tx.QueryRowContext(ctx, `SELECT i.email,i.code FROM web_invitations i
  JOIN web_projects p ON p.id=i.project_id
  WHERE p.slug=$1 AND p.archived_at IS NULL AND i.initial_admin AND i.accepted_at IS NULL`, slug).
		Scan(&invitation.Email, &invitation.Code)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &invitation, nil
}

func (s Store) insertInvitation(ctx context.Context, id, invitedBy, email, role string, initial bool) (web.Invitation, error) {
	invID, err := randomID()
	if err != nil {
		return web.Invitation{}, err
	}
	code, err := randomCode()
	if err != nil {
		return web.Invitation{}, err
	}
	if _, err := s.tx.ExecContext(ctx, `INSERT INTO web_invitations(id,project_id,email,role,code,invited_by,initial_admin)
  VALUES($1,$2,$3,$4,$5,$6,$7)`, invID, id, email, role, code, invitedBy, initial); err != nil {
		return web.Invitation{}, err
	}
	return web.Invitation{ID: invID, Email: email, Role: role, Code: code}, nil
}

func (s Store) LockInvitation(ctx context.Context, code string) (LockedInvitation, error) {
	var inv LockedInvitation
	err := s.tx.QueryRowContext(ctx, `SELECT id,project_id,email,role FROM web_invitations
  WHERE code=$1 AND accepted_at IS NULL FOR UPDATE`, code).
		Scan(&inv.ID, &inv.ProjectID, &inv.Email, &inv.Role)
	if errors.Is(err, sql.ErrNoRows) {
		return LockedInvitation{}, web.ErrNotFound
	}
	return inv, err
}

func (s Store) AcceptInvitation(ctx context.Context, inv LockedInvitation, userID string) error {
	result, err := s.tx.ExecContext(ctx, `UPDATE web_invitations SET accepted_at=now()
  WHERE id=$1 AND accepted_at IS NULL`, inv.ID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return web.ErrConflict
	}
	result, err = s.tx.ExecContext(ctx, `INSERT INTO web_members(project_id,user_id,role)
  VALUES($1,$2,$3) ON CONFLICT(project_id,user_id) DO NOTHING`, inv.ProjectID, userID, inv.Role)
	if err != nil {
		return err
	}
	n, err = result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return web.ErrConflict
	}
	return nil
}
