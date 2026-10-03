// Package httpapi is the HTTP transport: it implements api.ServerInterface
// with thin handlers that decode requests, call services and map results to
// the generated API types.
package httpapi

import (
	"log/slog"

	"github.com/moin84/sealr/backend/api"
	"github.com/moin84/sealr/backend/internal/audit"
	"github.com/moin84/sealr/backend/internal/identity"
	"github.com/moin84/sealr/backend/internal/invitation"
	"github.com/moin84/sealr/backend/internal/project"
	"github.com/moin84/sealr/backend/internal/secret"
)

type Options struct {
	CookieSecure   bool
	TrustProxy     bool
	TrustedOrigins []string
	// Requests per minute per client IP, overall and on brute-forceable paths.
	RateLimit     int
	AuthRateLimit int
	MaxBodyBytes  int64
}

type Services struct {
	Identity    *identity.Service
	Projects    *project.Service
	Invitations *invitation.Service
	Secrets     *secret.Service
	Audit       *audit.Recorder
}

type Server struct {
	identity    *identity.Service
	projects    *project.Service
	invitations *invitation.Service
	secrets     *secret.Service
	audit       *audit.Recorder
	opts        Options
	log         *slog.Logger
}

var _ api.ServerInterface = (*Server)(nil)

func NewServer(svc Services, opts Options, log *slog.Logger) *Server {
	return &Server{
		identity: svc.Identity, projects: svc.Projects, invitations: svc.Invitations,
		secrets: svc.Secrets, audit: svc.Audit, opts: opts, log: log,
	}
}
