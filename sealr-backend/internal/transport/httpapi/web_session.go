package httpapi

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"net/url"
	"sealr/backend/protocol/web"
	"strings"
	"time"
)

func secureRequest(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// csrfFor returns the current CSRF cookie value, or sets a new cookie.
func csrfFor(w http.ResponseWriter, r *http.Request) (string, error) {
	if cookie, err := r.Cookie(csrfCookie); err == nil && len(cookie.Value) >= 40 {
		return cookie.Value, nil
	}
	token, err := randomToken()
	if err != nil {
		return "", err
	}
	http.SetCookie(w, &http.Cookie{
		Name: csrfCookie, Value: token, Path: "/", HttpOnly: true,
		Secure: secureRequest(r), SameSite: http.SameSiteLaxMode, MaxAge: 12 * 60 * 60,
	})
	return token, nil
}

func parsePost(w http.ResponseWriter, r *http.Request) (url.Values, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, formLimit)
	if err := r.ParseForm(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return nil, false
	}
	return r.PostForm, true
}

func csrfValid(r *http.Request, form url.Values) bool {
	cookie, err := r.Cookie(csrfCookie)
	if err != nil || len(cookie.Value) < 40 {
		return false
	}
	token := form.Get("csrf_token")
	return len(token) == len(cookie.Value) &&
		subtle.ConstantTimeCompare([]byte(token), []byte(cookie.Value)) == 1
}

func (h *webHandler) postForm(w http.ResponseWriter, r *http.Request) (url.Values, bool) {
	form, ok := parsePost(w, r)
	if !ok {
		return nil, false
	}
	if !csrfValid(r, form) {
		h.errorPage(w, http.StatusForbidden, "Request expired", "Reload the page and try again.")
		return nil, false
	}
	return form, true
}

func sessionToken(r *http.Request) string {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func (h *webHandler) auth(r *http.Request) (web.Auth, error) {
	token := sessionToken(r)
	if token == "" {
		return web.Auth{}, web.ErrUnauthorized
	}
	return h.app.Session(r.Context(), token)
}

func setSession(w http.ResponseWriter, r *http.Request, token string) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: token, Path: "/", HttpOnly: true,
		Secure: secureRequest(r), SameSite: http.SameSiteLaxMode, MaxAge: sessionMaxAge,
	})
}

func clearSession(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: "", Path: "/", HttpOnly: true,
		Secure: secureRequest(r), SameSite: http.SameSiteLaxMode, MaxAge: -1, Expires: time.Unix(0, 0),
	})
}

func sessionExpired(w http.ResponseWriter, r *http.Request) {
	clearSession(w, r)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func publicBase(r *http.Request) string {
	scheme := "http"
	if secureRequest(r) {
		scheme = "https"
	}
	host := r.Host
	if host == "" {
		host = "localhost"
	}
	return scheme + "://" + host
}
