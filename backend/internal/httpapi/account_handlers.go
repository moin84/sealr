package httpapi

import (
	"net/http"

	"github.com/moin84/sealr/backend/api"
)

func (s *Server) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	var req api.UpdateProfileRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	user, err := s.identity.UpdateName(r.Context(), caller(r), req.Name)
	s.respond(w, r, http.StatusOK, toUser(user), err)
}

func (s *Server) ChangeEmail(w http.ResponseWriter, r *http.Request) {
	var req api.ChangeEmailRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	user, err := s.identity.ChangeEmail(r.Context(), caller(r), string(req.Email), req.CurrentPassword)
	s.respond(w, r, http.StatusOK, toUser(user), err)
}

func (s *Server) ChangePassword(w http.ResponseWriter, r *http.Request) {
	var req api.ChangePasswordRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	err := s.identity.ChangePassword(r.Context(), sessionFrom(r), req.CurrentPassword, req.NewPassword)
	s.respond(w, r, http.StatusNoContent, nil, err)
}
