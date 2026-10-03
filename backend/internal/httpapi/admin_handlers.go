package httpapi

import (
	"net/http"

	"github.com/moin84/sealr/backend/api"
)

const defaultAuditLimit = 100

func (s *Server) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.identity.ListUsers(r.Context(), caller(r))
	s.respond(w, r, http.StatusOK, map[string]any{"users": mapSlice(users, toUser)}, err)
}

func (s *Server) ListAudit(w http.ResponseWriter, r *http.Request, params api.ListAuditParams) {
	rows, err := s.audit.List(r.Context(), caller(r), int32(intOr(params.Limit, defaultAuditLimit)))
	s.respond(w, r, http.StatusOK, map[string]any{"entries": mapSlice(rows, toAuditEntry)}, err)
}
