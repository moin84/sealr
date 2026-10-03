package httpapi

import (
	"net/http"

	"github.com/moin84/sealr/backend/api"
	"github.com/moin84/sealr/backend/internal/identity"
)

func (s *Server) GetStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, api.Status{Initialized: s.identity.Initialized()})
}

func (s *Server) VerifySetupCode(w http.ResponseWriter, r *http.Request) {
	var req api.SetupVerifyRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	s.respond(w, r, http.StatusNoContent, nil, s.identity.VerifySetupCode(r.Context(), req.Code))
}

func (s *Server) Setup(w http.ResponseWriter, r *http.Request) {
	var req api.SetupRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	user, err := s.identity.Setup(r.Context(), identity.SetupInput{
		Code: req.Code, Email: string(req.Email), Name: deref(req.Name),
		Password: req.Password, OrganizationName: req.OrganizationName,
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	resp, err := s.login(w, r, user, req.Client)
	s.respond(w, r, http.StatusCreated, resp, err)
}

func (s *Server) Login(w http.ResponseWriter, r *http.Request) {
	var req api.LoginRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	user, err := s.identity.Login(r.Context(), string(req.Email), req.Password)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	resp, err := s.login(w, r, user, req.Client)
	s.respond(w, r, http.StatusOK, resp, err)
}

func (s *Server) Logout(w http.ResponseWriter, r *http.Request) {
	if err := s.identity.Logout(r.Context(), sessionFrom(r)); err != nil {
		s.fail(w, r, err)
		return
	}
	s.setCookie(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) GetMe(w http.ResponseWriter, r *http.Request) {
	p, err := s.identity.Me(r.Context(), caller(r))
	s.respond(w, r, http.StatusOK, api.Me{User: toUser(p.User), OrganizationName: p.OrganizationName, CanInvite: &p.CanInvite}, err)
}
