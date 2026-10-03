package secret

import (
	"context"

	"github.com/google/uuid"

	"github.com/moin84/sealr/backend/internal/apperr"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/domain"
	"github.com/moin84/sealr/backend/internal/store"
)

// ListTree returns a project's folders with their files.
func (s *Service) ListTree(ctx context.Context, user dbq.User, slug string) ([]Folder, error) {
	a, err := s.access.Authorize(ctx, user, slug, domain.RoleViewer)
	if err != nil {
		return nil, err
	}
	folders, err := s.store.ListFolders(ctx, a.Project.ID)
	if err != nil {
		return nil, err
	}
	files, err := s.store.ListFilesForProject(ctx, a.Project.ID)
	if err != nil {
		return nil, err
	}
	byFolder := map[uuid.UUID][]dbq.ListFilesForProjectRow{}
	for _, f := range files {
		byFolder[f.FolderID] = append(byFolder[f.FolderID], f)
	}
	out := make([]Folder, len(folders))
	for i, d := range folders {
		out[i] = Folder{Folder: d, Files: byFolder[d.ID]}
	}
	return out, nil
}

// CreateFolder adds an environment folder. Project admins only.
func (s *Service) CreateFolder(ctx context.Context, user dbq.User, slug, name string) (dbq.Folder, error) {
	a, err := s.access.Authorize(ctx, user, slug, domain.RoleAdmin)
	if err != nil {
		return dbq.Folder{}, err
	}
	d, err := s.store.CreateFolder(ctx, dbq.CreateFolderParams{ID: uuid.New(), ProjectID: a.Project.ID, Name: name})
	if store.IsUniqueViolation(err) {
		return d, apperr.Conflict("folder %q already exists", name)
	}
	if err != nil {
		return d, err
	}
	s.audit.RecordBy(ctx, user, "folder.create", slug+"/"+name)
	return d, nil
}

// DeleteFolder removes a folder with all its files and history. Admins only.
func (s *Service) DeleteFolder(ctx context.Context, user dbq.User, slug, name string) error {
	_, d, err := s.resolveFolder(ctx, user, slug, name, domain.RoleAdmin)
	if err != nil {
		return err
	}
	if err := s.store.DeleteFolder(ctx, d.ID); err != nil {
		return err
	}
	s.audit.RecordBy(ctx, user, "folder.delete", slug+"/"+name)
	return nil
}

// CreateFile adds an env file to a folder. Project admins only.
func (s *Service) CreateFile(ctx context.Context, user dbq.User, slug, folder, name string) (dbq.EnvFile, error) {
	_, d, err := s.resolveFolder(ctx, user, slug, folder, domain.RoleAdmin)
	if err != nil {
		return dbq.EnvFile{}, err
	}
	f, err := s.store.CreateFile(ctx, dbq.CreateFileParams{ID: uuid.New(), FolderID: d.ID, Name: name})
	if store.IsUniqueViolation(err) {
		return f, apperr.Conflict("file %q already exists in %q", name, folder)
	}
	if err != nil {
		return f, err
	}
	s.audit.RecordBy(ctx, user, "file.create", slug+"/"+folder+"/"+name)
	return f, nil
}

// DeleteFile removes a file with all its history. Project admins only.
func (s *Service) DeleteFile(ctx context.Context, user dbq.User, ref FileRef) error {
	t, err := s.resolveFile(ctx, user, ref, domain.RoleAdmin)
	if err != nil {
		return err
	}
	if err := s.store.DeleteFile(ctx, t.file.ID); err != nil {
		return err
	}
	s.audit.RecordBy(ctx, user, "file.delete", t.String())
	return nil
}
