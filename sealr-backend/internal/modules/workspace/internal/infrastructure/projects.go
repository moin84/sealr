package workspace

import (
	"context"
	"database/sql"
	"errors"
	"sealr/backend/internal/modules/workspace/internal/domain"
	"sealr/backend/protocol/web"
)

func ListProjects(ctx context.Context, tx *sql.Tx, userID string, all bool) ([]web.ProjectSummary, error) {
	rows, err := tx.QueryContext(ctx, `SELECT p.id,p.name,p.slug,COALESCE(m.role,''),m2.user_id
  FROM web_projects p LEFT JOIN web_members m ON m.project_id=p.id AND m.user_id=$1
  LEFT JOIN web_members m2 ON m2.project_id=p.id
  WHERE ($2 OR m.user_id IS NOT NULL) AND p.archived_at IS NULL
  ORDER BY p.created_at DESC, p.id, m2.user_id`, userID, all)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	projects := make([]web.ProjectSummary, 0)
	var previousID string
	for rows.Next() {
		var projectID string
		var projectName, projectSlug, role string
		var memberID sql.NullString
		if err := rows.Scan(&projectID, &projectName, &projectSlug, &role, &memberID); err != nil {
			return nil, err
		}
		if projectID != previousID {
			projects = append(projects, web.ProjectSummary{ID: projectID, Name: projectName, Slug: projectSlug, Role: role, Status: "Active"})
			previousID = projectID
		}
		if memberID.Valid {
			last := &projects[len(projects)-1]
			last.MemberIDs = append(last.MemberIDs, memberID.String)
		}
	}
	return projects, rows.Err()
}

func (s Store) CreateProject(ctx context.Context, name, createdBy string) (web.ProjectSummary, error) {
	return s.createProject(ctx, name, createdBy)
}

func (s Store) createProject(ctx context.Context, rawName, createdBy string) (web.ProjectSummary, error) {
	name, err := domain.NormalizeProjectName(rawName)
	if err != nil {
		return web.ProjectSummary{}, err
	}
	base := domain.Slug(name)
	if _, err := s.tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "workspace-slug:"+base); err != nil {
		return web.ProjectSummary{}, err
	}
	var slug string
	for n := 1; n <= 10000; n++ {
		candidate := domain.CandidateSlug(base, n)
		var exists bool
		if err := s.tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM web_projects WHERE slug=$1)", candidate).Scan(&exists); err != nil {
			return web.ProjectSummary{}, err
		}
		if !exists {
			slug = candidate
			break
		}
	}
	if slug == "" {
		return web.ProjectSummary{}, web.ErrConflict
	}
	id, err := randomID()
	if err != nil {
		return web.ProjectSummary{}, err
	}
	if _, err := s.tx.ExecContext(ctx, "INSERT INTO web_projects(id,name,slug,created_by) VALUES($1,$2,$3,$4)",
		id, name, slug, createdBy); err != nil {
		return web.ProjectSummary{}, err
	}
	return web.ProjectSummary{ID: id, Name: name, Slug: slug}, nil
}

func (s Store) projectID(ctx context.Context, slug string) (string, error) {
	var id string
	err := s.tx.QueryRowContext(ctx, "SELECT id FROM web_projects WHERE slug=$1 AND archived_at IS NULL", slug).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", web.ErrNotFound
	}
	return id, err
}

func (s Store) ArchiveProject(ctx context.Context, slug string) error {
	result, err := s.tx.ExecContext(ctx, "UPDATE web_projects SET archived_at=now() WHERE slug=$1 AND archived_at IS NULL", slug)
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
	return nil
}

// GetProjectForAdmin loads project metadata, members, pending invitations, and
// secret access requests without requiring a project membership. The caller
// must already be authorized (the app checks the super-admin role).
func (s Store) GetProjectForAdmin(ctx context.Context, slug string) (web.Project, error) {
	var p web.Project
	var projectID string
	err := s.tx.QueryRowContext(ctx, "SELECT id,name,slug FROM web_projects WHERE slug=$1 AND archived_at IS NULL", slug).
		Scan(&projectID, &p.Name, &p.Slug)
	if errors.Is(err, sql.ErrNoRows) {
		return web.Project{}, web.ErrNotFound
	}
	if err != nil {
		return web.Project{}, err
	}
	p.ID = projectID

	memberRows, err := s.tx.QueryContext(ctx, `SELECT user_id,role FROM web_members
  WHERE project_id=$1 ORDER BY CASE role WHEN 'admin' THEN 0 WHEN 'editor' THEN 1 ELSE 2 END, user_id`, projectID)
	if err != nil {
		return web.Project{}, err
	}
	defer memberRows.Close()
	for memberRows.Next() {
		var member web.Member
		if err := memberRows.Scan(&member.UserID, &member.Role); err != nil {
			return web.Project{}, err
		}
		p.Members = append(p.Members, member)
	}
	if err := memberRows.Err(); err != nil {
		return web.Project{}, err
	}

	invRows, err := s.tx.QueryContext(ctx, `SELECT id,email,role,code FROM web_invitations
  WHERE project_id=$1 AND accepted_at IS NULL ORDER BY created_at,id`, projectID)
	if err != nil {
		return web.Project{}, err
	}
	defer invRows.Close()
	for invRows.Next() {
		var invitation web.Invitation
		if err := invRows.Scan(&invitation.ID, &invitation.Email, &invitation.Role, &invitation.Code); err != nil {
			return web.Project{}, err
		}
		p.Invitations = append(p.Invitations, invitation)
	}
	if err := invRows.Err(); err != nil {
		return web.Project{}, err
	}

	requestRows, err := s.tx.QueryContext(ctx, `SELECT r.user_id,m.role,r.requested_at
  FROM web_key_requests r JOIN web_members m ON m.project_id=r.project_id AND m.user_id=r.user_id
  WHERE r.project_id=$1 AND r.resolved_at IS NULL ORDER BY r.requested_at,r.user_id`, projectID)
	if err != nil {
		return web.Project{}, err
	}
	defer requestRows.Close()
	for requestRows.Next() {
		var request web.SecretAccessRequest
		if err := requestRows.Scan(&request.UserID, &request.Role, &request.RequestedAt); err != nil {
			return web.Project{}, err
		}
		p.SecretAccessRequests = append(p.SecretAccessRequests, request)
	}
	return p, requestRows.Err()
}
func (s Store) GetProject(ctx context.Context, userID, slug string) (web.Project, error) {
	var p web.Project
	var projectID string
	err := s.tx.QueryRowContext(ctx, "SELECT id,name,slug FROM web_projects WHERE slug=$1 AND archived_at IS NULL", slug).
		Scan(&projectID, &p.Name, &p.Slug)
	if errors.Is(err, sql.ErrNoRows) {
		return web.Project{}, web.ErrNotFound
	}
	if err != nil {
		return web.Project{}, err
	}
	p.ID = projectID
	p.Role, err = s.memberRole(ctx, projectID, userID)
	if err != nil {
		return web.Project{}, err
	}
	if err := s.tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM web_key_requests
  WHERE project_id=$1 AND user_id=$2 AND resolved_at IS NULL)`, projectID, userID).Scan(&p.AccessRequestPending); err != nil {
		return web.Project{}, err
	}
	memberRows, err := s.tx.QueryContext(ctx, `SELECT user_id,role FROM web_members
  WHERE project_id=$1 ORDER BY CASE role WHEN 'admin' THEN 0 WHEN 'editor' THEN 1 ELSE 2 END, user_id`, projectID)
	if err != nil {
		return web.Project{}, err
	}
	defer memberRows.Close()
	for memberRows.Next() {
		var m web.Member
		if err := memberRows.Scan(&m.UserID, &m.Role); err != nil {
			return web.Project{}, err
		}
		p.Members = append(p.Members, m)
	}
	if err := memberRows.Err(); err != nil {
		return web.Project{}, err
	}
	if p.Role != web.ProjectAdmin {
		return p, nil
	}
	invRows, err := s.tx.QueryContext(ctx, `SELECT id,email,role,code FROM web_invitations
  WHERE project_id=$1 AND accepted_at IS NULL ORDER BY created_at, id`, projectID)
	if err != nil {
		return web.Project{}, err
	}
	defer invRows.Close()
	for invRows.Next() {
		var inv web.Invitation
		if err := invRows.Scan(&inv.ID, &inv.Email, &inv.Role, &inv.Code); err != nil {
			return web.Project{}, err
		}
		p.Invitations = append(p.Invitations, inv)
	}
	if err := invRows.Err(); err != nil {
		return web.Project{}, err
	}
	requestRows, err := s.tx.QueryContext(ctx, `SELECT r.user_id,m.role,r.requested_at
  FROM web_key_requests r JOIN web_members m ON m.project_id=r.project_id AND m.user_id=r.user_id
  WHERE r.project_id=$1 AND r.resolved_at IS NULL ORDER BY r.requested_at,r.user_id`, projectID)
	if err != nil {
		return web.Project{}, err
	}
	defer requestRows.Close()
	for requestRows.Next() {
		var request web.SecretAccessRequest
		if err := requestRows.Scan(&request.UserID, &request.Role, &request.RequestedAt); err != nil {
			return web.Project{}, err
		}
		p.SecretAccessRequests = append(p.SecretAccessRequests, request)
	}
	return p, requestRows.Err()
}
