package httpapi

import (
	"net/http"

	"github.com/moin84/sealr/backend/api"
	"github.com/moin84/sealr/backend/internal/domain"
)

func (s *Server) ListProjects(w http.ResponseWriter, r *http.Request) {
	ps, err := s.projects.List(r.Context(), caller(r))
	s.respond(w, r, http.StatusOK, map[string]any{"projects": mapSlice(ps, toProject)}, err)
}

func (s *Server) CreateProject(w http.ResponseWriter, r *http.Request) {
	var req api.CreateProjectRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p, err := s.projects.Create(r.Context(), caller(r), req.Name)
	s.respond(w, r, http.StatusCreated, toProject(p), err)
}

func (s *Server) GetProject(w http.ResponseWriter, r *http.Request, slug api.Slug) {
	p, err := s.projects.Authorize(r.Context(), caller(r), slug, domain.RoleViewer)
	s.respond(w, r, http.StatusOK, toProject(p), err)
}

func (s *Server) ListMembers(w http.ResponseWriter, r *http.Request, slug api.Slug) {
	rows, err := s.projects.ListMembers(r.Context(), caller(r), slug)
	s.respond(w, r, http.StatusOK, map[string]any{"members": mapSlice(rows, toMemberRow)}, err)
}

func (s *Server) AddMember(w http.ResponseWriter, r *http.Request, slug api.Slug) {
	var req api.AddMemberRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	m, err := s.projects.AddMember(r.Context(), caller(r), slug, req.UserId, domain.Role(req.Role))
	s.respond(w, r, http.StatusCreated, toMember(m), err)
}

func (s *Server) UpdateMember(w http.ResponseWriter, r *http.Request, slug api.Slug, userID api.UserId) {
	var req api.UpdateMemberRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	m, err := s.projects.UpdateMemberRole(r.Context(), caller(r), slug, userID, domain.Role(req.Role))
	s.respond(w, r, http.StatusOK, toMember(m), err)
}

func (s *Server) RemoveMember(w http.ResponseWriter, r *http.Request, slug api.Slug, userID api.UserId) {
	s.respond(w, r, http.StatusNoContent, nil, s.projects.RemoveMember(r.Context(), caller(r), slug, userID))
}
