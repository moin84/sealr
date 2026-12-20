package workspace

import (
	"context"
	"database/sql"
	"errors"
	"sealr/backend/protocol/web"
)

func (s Store) memberRole(ctx context.Context, projectID, userID string) (string, error) {
	var role string
	err := s.tx.QueryRowContext(ctx, "SELECT role FROM web_members WHERE project_id=$1 AND user_id=$2", projectID, userID).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) {
		return "", web.ErrForbidden
	}
	return role, err
}

// RoleBySlug returns the member's role or a denial. A missing project and
// nonmembership are distinguishable only inside the backend.
func (s Store) RoleBySlug(ctx context.Context, slug, userID string) (string, error) {
	id, err := s.projectID(ctx, slug)
	if err != nil {
		return "", err
	}
	return s.memberRole(ctx, id, userID)
}

func (s Store) RemoveMember(ctx context.Context, slug, userID string) error {
	projectID, err := s.projectID(ctx, slug)
	if err != nil {
		return err
	}
	result, err := s.tx.ExecContext(ctx, "DELETE FROM web_members WHERE project_id=$1 AND user_id=$2", projectID, userID)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return web.ErrNotFound
	}
	if _, err := s.tx.ExecContext(ctx, "DELETE FROM web_key_requests WHERE project_id=$1 AND user_id=$2", projectID, userID); err != nil {
		return err
	}
	return nil
}

func (s Store) UpdateMemberRole(ctx context.Context, slug, userID, role string) error {
	if !web.ProjectRole(role) {
		return web.ErrInvalid
	}
	projectID, err := s.projectID(ctx, slug)
	if err != nil {
		return err
	}
	var current string
	err = s.tx.QueryRowContext(ctx, "SELECT role FROM web_members WHERE project_id=$1 AND user_id=$2 FOR UPDATE", projectID, userID).Scan(&current)
	if errors.Is(err, sql.ErrNoRows) {
		return web.ErrNotFound
	}
	if err != nil {
		return err
	}
	if current == web.ProjectAdmin && role != web.ProjectAdmin {
		var admins int
		if err := s.tx.QueryRowContext(ctx, "SELECT count(*) FROM web_members WHERE project_id=$1 AND role=$2", projectID, web.ProjectAdmin).Scan(&admins); err != nil {
			return err
		}
		if admins <= 1 {
			return web.ErrLastAdmin
		}
	}
	_, err = s.tx.ExecContext(ctx, "UPDATE web_members SET role=$3 WHERE project_id=$1 AND user_id=$2", projectID, userID, role)
	return err
}
