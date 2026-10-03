// Package middleware holds the HTTP middleware: security headers, API
// defaults, client IP resolution, rate limiting and CSRF protection.
package middleware

import (
	"net/http"

	"github.com/unrolled/secure"
)

const contentSecurityPolicy = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; " +
	"form-action 'self'; frame-ancestors 'none'"

// SecurityHeaders sets CSP, HSTS (on HTTPS), framing and referrer policies.
func SecurityHeaders() func(http.Handler) http.Handler {
	return secure.New(secure.Options{
		ContentTypeNosniff:        true,
		FrameDeny:                 true,
		ReferrerPolicy:            "no-referrer",
		ContentSecurityPolicy:     contentSecurityPolicy,
		PermissionsPolicy:         "camera=(), microphone=(), geolocation=(), payment=()",
		CrossOriginOpenerPolicy:   "same-origin",
		CrossOriginResourcePolicy: "same-origin",
		STSSeconds:                63072000,
		STSIncludeSubdomains:      true,
		SSLProxyHeaders:           map[string]string{"X-Forwarded-Proto": "https"},
	}).Handler
}

// APIDefaults disables caching of API responses (they may hold secrets) and
// caps request bodies.
func APIDefaults(maxBodyBytes int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
			next.ServeHTTP(w, r)
		})
	}
}
