package project

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/moin84/sealr/backend/internal/apperr"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/domain"
)

// List returns the projects the caller can see, with their role on each.
func (s *Service) List(ctx context.Context, user dbq.User) ([]Access, error) {
	if user.IsSuperAdmin {
		ps, err := s.store.ListAllProjects(ctx)
		if err != nil {
			return nil, err
		}
		out := make([]Access, len(ps))
		for i, p := range ps {
			out[i] = Access{Project: p, Role: domain.RoleAdmin}
		}
		return out, nil
	}
	rows, err := s.store.ListProjectsForUser(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	out := make([]Access, len(rows))
	for i, r := range rows {
		out[i] = Access{Project: r.Project, Role: domain.Role(r.Role)}
	}
	return out, nil
}

// Create makes a project with a unique slug and its own data encryption key.
// Super admin only.
func (s *Service) Create(ctx context.Context, user dbq.User, name string) (Access, error) {
	if !user.IsSuperAdmin {
		return Access{}, apperr.Forbidden("only the super admin can create projects")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return Access{}, apperr.Invalid("project name is required")
	}
	slug, err := s.uniqueSlug(ctx, slugify(name))
	if err != nil {
		return Access{}, err
	}
	id := uuid.New()
	dek, err := s.keys.NewWrappedDEK(id)
	if err != nil {
		return Access{}, err
	}
	p, err := s.store.CreateProject(ctx, dbq.CreateProjectParams{
		ID: id, Name: name, Slug: slug, DekWrapped: dek, CreatedBy: user.ID,
	})
	if err != nil {
		return Access{}, err
	}
	s.audit.RecordBy(ctx, user, "project.create", slug)
	return Access{Project: p, Role: domain.RoleAdmin}, nil
}

func (s *Service) uniqueSlug(ctx context.Context, base string) (string, error) {
	slug := base
	for i := 2; ; i++ {
		exists, err := s.store.SlugExists(ctx, slug)
		if err != nil || !exists {
			return slug, err
		}
		slug = fmt.Sprintf("%s-%d", base, i)
	}
}
