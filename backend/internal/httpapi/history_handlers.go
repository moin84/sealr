package httpapi

import (
	"net/http"

	"github.com/moin84/sealr/backend/api"
	"github.com/moin84/sealr/backend/internal/secret"
)

const defaultCommitLimit = 50

func (s *Server) ListCommits(w http.ResponseWriter, r *http.Request, slug api.Slug, folder api.FolderName, file api.FileName, params api.ListCommitsParams) {
	ref := secret.FileRef{Slug: slug, Folder: folder, File: file}
	commits, err := s.secrets.ListCommits(r.Context(), caller(r), ref, int32(intOr(params.Limit, defaultCommitLimit)))
	s.respond(w, r, http.StatusOK, map[string]any{"commits": mapSlice(commits, toCommitSummary)}, err)
}

func (s *Server) GetCommit(w http.ResponseWriter, r *http.Request, slug api.Slug, folder api.FolderName, file api.FileName, commitID api.CommitId) {
	d, err := s.secrets.GetCommit(r.Context(), caller(r), secret.FileRef{Slug: slug, Folder: folder, File: file}, commitID)
	s.respond(w, r, http.StatusOK, toCommitDetail(d), err)
}

func (s *Server) RevertCommit(w http.ResponseWriter, r *http.Request, slug api.Slug, folder api.FolderName, file api.FileName, commitID api.CommitId) {
	res, err := s.secrets.Revert(r.Context(), caller(r), secret.FileRef{Slug: slug, Folder: folder, File: file}, commitID)
	s.respond(w, r, http.StatusOK, toCommitResult(res), err)
}

func (s *Server) VerifyHistory(w http.ResponseWriter, r *http.Request, slug api.Slug, folder api.FolderName, file api.FileName) {
	v, err := s.secrets.Verify(r.Context(), caller(r), secret.FileRef{Slug: slug, Folder: folder, File: file})
	s.respond(w, r, http.StatusOK, api.VerifyResult{Valid: v.Valid, CommitsChecked: v.CommitsChecked, BrokenAt: v.BrokenAt}, err)
}
