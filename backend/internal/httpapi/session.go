package httpapi

import (
	"context"
	"net/http"
	"strings"

	"github.com/moin84/sealr/backend/api"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/domain"
	"github.com/moin84/sealr/backend/internal/identity"
)

type ctxKey int

const sessionKey ctxKey = 0

// Routes reachable without a session, and before the instance is set up.
var (
	publicPaths = map[string]bool{
		"/api/v1/status": true, "/api/v1/setup/verify": true, "/api/v1/setup": true,
		"/api/v1/auth/login": true, "/api/v1/invitations/lookup": true, "/api/v1/invitations/accept": true,
	}
	preSetupPaths = map[string]bool{
		"/api/v1/status": true, "/api/v1/setup/verify": true, "/api/v1/setup": true,
	}
)

func sessionFrom(r *http.Request) *identity.Session {
	s, _ := r.Context().Value(sessionKey).(*identity.Session)
	return s
}

// caller is the logged-in user; authenticate guarantees it on protected routes.
func caller(r *http.Request) dbq.User { return sessionFrom(r).User }

// gate answers "No access" to everything until the super admin signs up.
func (s *Server) gate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.identity.Initialized() && !preSetupPaths[r.URL.Path] {
			writeError(w, http.StatusForbidden, "No access")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// authenticate loads the session from a bearer token or the session cookie
// and rejects unauthenticated calls to protected routes.
func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token := s.tokenFrom(r); token != "" {
			sess, err := s.identity.Authenticate(r.Context(), token)
			if err != nil {
				s.fail(w, r, err)
				return
			}
			if sess != nil {
				r = r.WithContext(context.WithValue(r.Context(), sessionKey, sess))
			}
		}
		if sessionFrom(r) == nil && !publicPaths[r.URL.Path] {
			writeError(w, http.StatusUnauthorized, "not logged in")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) tokenFrom(r *http.Request) string {
	if h := r.Header.Get("Authorization"); len(h) > 7 && strings.EqualFold(h[:7], "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	if c, err := r.Cookie(s.cookieName()); err == nil {
		return c.Value
	}
	return ""
}

// The __Host- prefix pins the cookie to this host, path / and HTTPS.
func (s *Server) cookieName() string {
	if s.opts.CookieSecure {
		return "__Host-sealr_session"
	}
	return "sealr_session"
}

// login starts a session. Browsers get an httpOnly cookie; the CLI gets the
// bearer token in the response body.
func (s *Server) login(w http.ResponseWriter, r *http.Request, user dbq.User, client *api.ClientKind) (api.AuthResponse, error) {
	kind := domain.ClientWeb
	if client != nil && *client == api.Cli {
		kind = domain.ClientCLI
	}
	sess, err := s.identity.StartSession(r.Context(), user, kind)
	if err != nil {
		return api.AuthResponse{}, err
	}
	resp := api.AuthResponse{User: toUser(user)}
	if kind == domain.ClientCLI {
		resp.Token = &sess.Token
		return resp, nil
	}
	s.setCookie(w, sess.Token, int(sess.TTL.Seconds()))
	return resp, nil
}

func (s *Server) setCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: s.cookieName(), Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: s.opts.CookieSecure, SameSite: http.SameSiteStrictMode,
	})
}
