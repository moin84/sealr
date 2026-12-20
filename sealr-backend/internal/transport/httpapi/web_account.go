package httpapi

import (
	"errors"
	"net/http"
	"sealr/backend/protocol/web"
)

func (h *webHandler) root(w http.ResponseWriter, r *http.Request) {
	if !h.ready(w) {
		return
	}
	needsSetup, err := h.app.SetupStatus(r.Context())
	if err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	csrf, err := csrfFor(w, r)
	if err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	if needsSetup {
		writePage(w, http.StatusOK, pageData{View: "setup", CSRF: csrf, Error: ""})
		return
	}
	auth, err := h.auth(r)
	if errors.Is(err, web.ErrUnauthorized) {
		if sessionToken(r) != "" {
			clearSession(w, r)
		}
		writePage(w, http.StatusOK, pageData{View: "login", CSRF: csrf, Error: "", Notice: loginNotice(r)})
		return
	}
	if err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	h.renderHome(w, r, http.StatusOK, auth, "", homeNotice(r))
}

func loginNotice(r *http.Request) string {
	if r.URL.Query().Get("notice") == "logged-out" {
		return "You have been logged out."
	}
	return ""
}

func homeNotice(r *http.Request) string {
	switch r.URL.Query().Get("notice") {
	case "logged-out":
		return "You have been logged out."
	case "password-updated":
		return "Password updated. Other sessions were logged out."
	case "project-archived":
		return "Project archived."
	}
	return ""
}

func (h *webHandler) setupPage(w http.ResponseWriter, r *http.Request) {
	if !h.ready(w) {
		return
	}
	needsSetup, err := h.app.SetupStatus(r.Context())
	if err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	if !needsSetup {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	csrf, err := csrfFor(w, r)
	if err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	writePage(w, http.StatusOK, pageData{View: "setup", CSRF: csrf, Error: ""})
}

func (h *webHandler) loginPage(w http.ResponseWriter, r *http.Request) {
	if !h.ready(w) {
		return
	}
	needsSetup, err := h.app.SetupStatus(r.Context())
	if err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	if needsSetup {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if _, err := h.auth(r); err == nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	csrf, err := csrfFor(w, r)
	if err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	writePage(w, http.StatusOK, pageData{View: "login", CSRF: csrf, Error: "", Notice: loginNotice(r)})
}

func (h *webHandler) logout(w http.ResponseWriter, r *http.Request) {
	if !h.ready(w) {
		return
	}
	if _, ok := h.postForm(w, r); !ok {
		return
	}
	if token := sessionToken(r); token != "" {
		_ = h.app.Logout(r.Context(), token)
	}
	clearSession(w, r)
	http.Redirect(w, r, "/?notice=logged-out", http.StatusSeeOther)
}

func (h *webHandler) passwordPage(w http.ResponseWriter, r *http.Request) {
	if !h.ready(w) {
		return
	}
	auth, err := h.auth(r)
	if errors.Is(err, web.ErrUnauthorized) {
		sessionExpired(w, r)
		return
	}
	if err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	csrf, err := csrfFor(w, r)
	if err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	writePage(w, http.StatusOK, pageData{View: "password", CSRF: csrf, User: pageAccount(auth.User)})
}
