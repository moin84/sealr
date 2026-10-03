package httpapi

import (
	"net/http"

	"github.com/moin84/sealr/backend/api"
	"github.com/moin84/sealr/backend/internal/domain"
	"github.com/moin84/sealr/backend/internal/invitation"
)

func (s *Server) CreateInvitation(w http.ResponseWriter, r *http.Request) {
	var req api.CreateInvitationRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	var grants []invitation.Grant
	if req.Grants != nil {
		grants = mapSlice(*req.Grants, func(g api.InvitationGrant) invitation.Grant {
			return invitation.Grant{ProjectSlug: g.ProjectSlug, Role: domain.Role(g.Role)}
		})
	}
	created, err := s.invitations.Create(r.Context(), caller(r), string(req.Email), grants)
	s.respond(w, r, http.StatusCreated, api.CreatedInvitation{Code: created.Code, Invitation: toInvitation(created.Invitation)}, err)
}

func (s *Server) ListInvitations(w http.ResponseWriter, r *http.Request) {
	views, err := s.invitations.List(r.Context(), caller(r))
	s.respond(w, r, http.StatusOK, map[string]any{"invitations": mapSlice(views, toInvitation)}, err)
}

func (s *Server) RevokeInvitation(w http.ResponseWriter, r *http.Request, id api.InvitationId) {
	s.respond(w, r, http.StatusNoContent, nil, s.invitations.Revoke(r.Context(), caller(r), id))
}

func (s *Server) LookupInvitation(w http.ResponseWriter, r *http.Request) {
	var req api.InvitationCodeRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	v, err := s.invitations.Lookup(r.Context(), req.Code)
	s.respond(w, r, http.StatusOK, api.InvitationLookup{Email: v.Email, Grants: mapSlice(v.Grants, toGrant)}, err)
}

func (s *Server) AcceptInvitation(w http.ResponseWriter, r *http.Request) {
	var req api.AcceptInvitationRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	user, err := s.invitations.Accept(r.Context(), req.Code, req.Name, req.Password)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	resp, err := s.login(w, r, user, req.Client)
	s.respond(w, r, http.StatusCreated, resp, err)
}
