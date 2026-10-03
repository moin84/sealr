package httpapi

import (
	"net/http"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	nethttpmiddleware "github.com/oapi-codegen/nethttp-middleware"

	"github.com/moin84/sealr/backend/api"
	mw "github.com/moin84/sealr/backend/internal/httpapi/middleware"
)

const rateLimitWindow = time.Minute

// Brute-forceable endpoints (anything that checks a password or code) get a
// much stricter rate limit (AuthRateLimit).
var sensitivePaths = map[string]bool{
	"/api/v1/setup/verify": true, "/api/v1/setup": true, "/api/v1/auth/login": true,
	"/api/v1/invitations/lookup": true, "/api/v1/invitations/accept": true,
	"/api/v1/me/email": true, "/api/v1/me/password": true,
}

// Handler builds the full HTTP handler: the API under /api and the web app
// (served by web) everywhere else.
func (s *Server) Handler(web http.Handler) (http.Handler, error) {
	spec, err := api.GetSwagger()
	if err != nil {
		return nil, err
	}
	spec.Servers = nil
	deny := func(msg string, status int) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) { writeError(w, status, msg) }
	}
	csrf, err := mw.CSRF(s.opts.TrustedOrigins, deny("cross-origin request blocked", http.StatusForbidden))
	if err != nil {
		return nil, err
	}
	ip := mw.ClientIP(s.opts.TrustProxy)
	tooMany := deny("too many requests, slow down", http.StatusTooManyRequests)

	r := chi.NewRouter()
	r.Use(chimw.Recoverer, mw.SecurityHeaders())
	r.Group(func(r chi.Router) {
		r.Use(
			mw.APIDefaults(s.opts.MaxBodyBytes),
			mw.RequestMeta(ip),
			csrf,
			mw.RateLimit(s.opts.RateLimit, rateLimitWindow, ip, tooMany),
			mw.Only(sensitivePaths, mw.RateLimit(s.opts.AuthRateLimit, rateLimitWindow, ip, tooMany)),
			s.gate,
			s.authenticate,
			requestValidator(spec),
		)
		api.HandlerWithOptions(s, api.ChiServerOptions{
			BaseRouter: r,
			ErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
				writeError(w, http.StatusBadRequest, err.Error())
			},
		})
		r.HandleFunc("/api/*", deny("not found", http.StatusNotFound))
	})
	r.Handle("/*", web)
	return r, nil
}

// requestValidator rejects requests that don't match the OpenAPI schema
// (types, formats, patterns, lengths). Authentication is handled separately.
func requestValidator(spec *openapi3.T) func(http.Handler) http.Handler {
	return nethttpmiddleware.OapiRequestValidatorWithOptions(spec, &nethttpmiddleware.Options{
		Options:              openapi3filter.Options{AuthenticationFunc: openapi3filter.NoopAuthenticationFunc},
		DoNotValidateServers: true,
		ErrorHandler:         func(w http.ResponseWriter, msg string, status int) { writeError(w, status, msg) },
	})
}
