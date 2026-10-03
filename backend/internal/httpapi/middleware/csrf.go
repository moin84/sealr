package middleware

import "net/http"

// CSRF rejects cross-origin state-changing browser requests (checked via
// Sec-Fetch-Site / Origin). Non-browser clients such as the CLI send neither
// header and are unaffected; they authenticate with bearer tokens anyway.
func CSRF(trustedOrigins []string, onDeny http.HandlerFunc) (func(http.Handler) http.Handler, error) {
	p := http.NewCrossOriginProtection()
	for _, o := range trustedOrigins {
		if err := p.AddTrustedOrigin(o); err != nil {
			return nil, err
		}
	}
	p.SetDenyHandler(onDeny)
	return p.Handler, nil
}
