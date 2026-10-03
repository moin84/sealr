package httpapi

import (
	"net/http"

	"github.com/moin84/sealr/backend/api"
	"github.com/moin84/sealr/backend/internal/secret"
)

func (s *Server) ListFolders(w http.ResponseWriter, r *http.Request, slug api.Slug) {
	folders, err := s.secrets.ListTree(r.Context(), caller(r), slug)
	s.respond(w, r, http.StatusOK, map[string]any{"folders": mapSlice(folders, toFolder)}, err)
}

func (s *Server) CreateFolder(w http.ResponseWriter, r *http.Request, slug api.Slug) {
	var req api.CreateFolderRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	d, err := s.secrets.CreateFolder(r.Context(), caller(r), slug, req.Name)
	s.respond(w, r, http.StatusCreated, api.Folder{Id: d.ID, Name: d.Name, Files: []api.EnvFile{}}, err)
}

func (s *Server) DeleteFolder(w http.ResponseWriter, r *http.Request, slug api.Slug, folder api.FolderName) {
	s.respond(w, r, http.StatusNoContent, nil, s.secrets.DeleteFolder(r.Context(), caller(r), slug, folder))
}

func (s *Server) CreateFile(w http.ResponseWriter, r *http.Request, slug api.Slug, folder api.FolderName) {
	var req api.CreateFileRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	f, err := s.secrets.CreateFile(r.Context(), caller(r), slug, folder, req.Name)
	s.respond(w, r, http.StatusCreated, api.EnvFile{Id: f.ID, Name: f.Name, CreatedAt: f.CreatedAt}, err)
}

func (s *Server) DeleteFile(w http.ResponseWriter, r *http.Request, slug api.Slug, folder api.FolderName, file api.FileName) {
	ref := secret.FileRef{Slug: slug, Folder: folder, File: file}
	s.respond(w, r, http.StatusNoContent, nil, s.secrets.DeleteFile(r.Context(), caller(r), ref))
}
