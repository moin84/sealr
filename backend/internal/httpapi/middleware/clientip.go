package middleware

import (
	"net"
	"net/http"
	"strings"

	"github.com/moin84/sealr/backend/internal/reqctx"
)

// ClientIP returns a function resolving the caller's IP. X-Forwarded-For is
// trusted only behind a reverse proxy we control; then the right-most entry
// (the one our proxy appended) is used, so clients cannot spoof it.
func ClientIP(trustProxy bool) func(*http.Request) string {
	return func(r *http.Request) string {
		if trustProxy {
			if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
				parts := strings.Split(xff, ",")
				if ip := strings.TrimSpace(parts[len(parts)-1]); net.ParseIP(ip) != nil {
					return ip
				}
			}
		}
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			return r.RemoteAddr
		}
		return host
	}
}

// RequestMeta stores the client IP and user agent for services (auditing).
func RequestMeta(ip func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := reqctx.With(r.Context(), reqctx.Meta{IP: ip(r), UserAgent: r.UserAgent()})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
