package httpapi

import (
	"errors"
	"net/http"
	"net/url"
	"sealr/backend/protocol/web"
)

func (h *webHandler) invite(w http.ResponseWriter, r *http.Request) {
	if !h.ready(w) {
		return
	}
	form, ok := h.postForm(w, r)
	if !ok {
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
	slug := r.PathValue("slug")
	_, err = h.app.Invite(r.Context(), auth.User.ID, slug, form.Get("email"), form.Get("role"))
	if err == nil {
		http.Redirect(w, r, "/projects/"+url.PathEscape(slug), http.StatusSeeOther)
		return
	}
	switch {
	case errors.Is(err, web.ErrInvalid):
		h.renderProject(w, r, http.StatusBadRequest, auth, slug, "Enter a valid email and choose admin, editor or viewer.")
	case errors.Is(err, web.ErrConflict):
		h.renderProject(w, r, http.StatusConflict, auth, slug, "That email is already a member or has a pending invitation.")
	case errors.Is(err, web.ErrForbidden):
		h.errorPage(w, http.StatusForbidden, "Not allowed", "Only project admins can invite people.")
	case errors.Is(err, web.ErrNotFound):
		h.errorPage(w, http.StatusNotFound, "Project not found", "You do not have access to this project.")
	default:
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
	}
}

func (h *webHandler) renderInvite(w http.ResponseWriter, r *http.Request, status int, info web.InviteInfo, user *pageUser, join bool, errMsg string) {
	csrf, err := csrfFor(w, r)
	if err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	writePage(w, status, pageData{View: "invite", CSRF: csrf, User: user, Invite: &info, Join: join, Error: errMsg})
}

func (h *webHandler) invitePage(w http.ResponseWriter, r *http.Request) {
	if !h.ready(w) {
		return
	}
	if _, err := csrfFor(w, r); err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	info, err := h.app.Invitation(r.Context(), r.PathValue("code"))
	if errors.Is(err, web.ErrNotFound) {
		h.errorPage(w, http.StatusNotFound, "Invitation unavailable", "This invitation link is invalid or has already been used.")
		return
	}
	if err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	auth, authErr := h.auth(r)
	if authErr == nil {
		if auth.User.Email != info.Email {
			h.errorPage(w, http.StatusForbidden, "Wrong account", "This invitation is for a different email address. Sign out and reopen the link.")
			return
		}
		user := pageAccount(auth.User)
		h.renderInvite(w, r, http.StatusOK, info, user, true, "")
		return
	}
	if !errors.Is(authErr, web.ErrUnauthorized) {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	h.renderInvite(w, r, http.StatusOK, info, nil, false, "")
}

func (h *webHandler) acceptInvite(w http.ResponseWriter, r *http.Request) {
	if !h.ready(w) {
		return
	}
	_, ok := h.postForm(w, r)
	if !ok {
		return
	}
	code := r.PathValue("code")
	info, err := h.app.Invitation(r.Context(), code)
	if errors.Is(err, web.ErrNotFound) {
		h.errorPage(w, http.StatusNotFound, "Invitation unavailable", "This invitation link is invalid or has already been used.")
		return
	}
	if err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	auth, authErr := h.auth(r)
	if authErr == nil {
		if auth.User.Email != info.Email {
			h.errorPage(w, http.StatusForbidden, "Wrong account", "This invitation is for a different email address. Sign out and reopen the link.")
			return
		}
		err := h.app.AcceptInvite(r.Context(), code, auth.User.ID)
		if err == nil {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		switch {
		case errors.Is(err, web.ErrConflict):
			user := pageAccount(auth.User)
			h.renderInvite(w, r, http.StatusConflict, info, user, true, "You are already a member of this project.")
		case errors.Is(err, web.ErrNotFound):
			h.errorPage(w, http.StatusNotFound, "Invitation unavailable", "This invitation link is invalid or has already been used.")
		case errors.Is(err, web.ErrForbidden):
			h.errorPage(w, http.StatusForbidden, "Not allowed", "This invitation is for a different email address.")
		default:
			h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		}
		return
	}
	if !errors.Is(authErr, web.ErrUnauthorized) {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	h.renderInvite(w, r, http.StatusUnauthorized, info, nil, false, "Use the invitation page to create an account with secure sign-in.")
}
