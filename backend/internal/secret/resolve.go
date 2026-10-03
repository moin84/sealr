package secret

import (
	"context"
	"fmt"

	"github.com/moin84/sealr/backend/internal/apperr"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/domain"
	"github.com/moin84/sealr/backend/internal/project"
	"github.com/moin84/sealr/backend/internal/store"
)

// target is a resolved env file plus the caller's access to its project.
type target struct {
	project.Access
	folder dbq.Folder
	file   dbq.EnvFile
}

func (t target) String() string {
	return fmt.Sprintf("%s/%s/%s", t.Project.Slug, t.folder.Name, t.file.Name)
}

func (s *Service) resolveFolder(ctx context.Context, user dbq.User, slug, folder string, min domain.Role) (project.Access, dbq.Folder, error) {
	a, err := s.access.Authorize(ctx, user, slug, min)
	if err != nil {
		return a, dbq.Folder{}, err
	}
	d, err := s.store.GetFolder(ctx, dbq.GetFolderParams{ProjectID: a.Project.ID, Name: folder})
	if store.IsNoRows(err) {
		return a, d, apperr.NotFound("folder %q not found", folder)
	}
	return a, d, err
}

func (s *Service) resolveFile(ctx context.Context, user dbq.User, ref FileRef, min domain.Role) (target, error) {
	a, d, err := s.resolveFolder(ctx, user, ref.Slug, ref.Folder, min)
	if err != nil {
		return target{}, err
	}
	f, err := s.store.GetFile(ctx, dbq.GetFileParams{FolderID: d.ID, Name: ref.File})
	if store.IsNoRows(err) {
		return target{}, apperr.NotFound("file %q not found in folder %q", ref.File, ref.Folder)
	}
	return target{Access: a, folder: d, file: f}, err
}
