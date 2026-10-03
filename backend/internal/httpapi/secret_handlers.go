package httpapi

import (
	"net/http"

	"github.com/moin84/sealr/backend/api"
	"github.com/moin84/sealr/backend/internal/domain"
	"github.com/moin84/sealr/backend/internal/secret"
)

func (s *Server) ListSecrets(w http.ResponseWriter, r *http.Request, slug api.Slug, folder api.FolderName, file api.FileName) {
	list, err := s.secrets.ListSecrets(r.Context(), caller(r), secret.FileRef{Slug: slug, Folder: folder, File: file})
	s.respond(w, r, http.StatusOK, api.SecretList{HeadCommitId: list.Head, Secrets: mapSlice(list.Secrets, toSecret)}, err)
}

func (s *Server) CreateCommit(w http.ResponseWriter, r *http.Request, slug api.Slug, folder api.FolderName, file api.FileName) {
	var req api.CreateCommitRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := checkChangeValues(req.Changes); err != nil {
		s.fail(w, r, err)
		return
	}
	changes := mapSlice(req.Changes, func(c api.Change) secret.Change {
		return secret.Change{Key: c.Key, Op: domain.ChangeOp(c.Op), Value: deref(c.Value)}
	})
	res, err := s.secrets.Commit(r.Context(), caller(r), secret.FileRef{Slug: slug, Folder: folder, File: file},
		secret.CommitInput{Base: req.BaseCommitId, Message: deref(req.Message), Changes: changes})
	s.respond(w, r, http.StatusOK, toCommitResult(res), err)
}

func (s *Server) ReplaceSecrets(w http.ResponseWriter, r *http.Request, slug api.Slug, folder api.FolderName, file api.FileName) {
	var req api.ReplaceSecretsRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	kvs := mapSlice(req.Secrets, func(kv api.KeyValue) secret.KeyValue { return secret.KeyValue{Key: kv.Key, Value: kv.Value} })
	res, err := s.secrets.Replace(r.Context(), caller(r), secret.FileRef{Slug: slug, Folder: folder, File: file},
		secret.ReplaceInput{Base: req.BaseCommitId, Message: deref(req.Message), Secrets: kvs})
	s.respond(w, r, http.StatusOK, toCommitResult(res), err)
}

func (s *Server) GetKeyHistory(w http.ResponseWriter, r *http.Request, slug api.Slug, folder api.FolderName, file api.FileName, key string) {
	entries, err := s.secrets.KeyHistory(r.Context(), caller(r), secret.FileRef{Slug: slug, Folder: folder, File: file}, key)
	s.respond(w, r, http.StatusOK, api.KeyHistory{Key: key, Entries: mapSlice(entries, toKeyHistoryEntry)}, err)
}
