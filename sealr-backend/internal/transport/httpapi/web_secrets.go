package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	domain "sealr/backend/protocol/projects"
	"sealr/backend/protocol/web"
)

func (h *webHandler) projectSecrets(w http.ResponseWriter, r *http.Request) {
	if !h.opaqueReady(w, r) {
		return
	}
	app, ok := h.app.(BrowserSecretsApplication)
	if !ok {
		h.writeAPIError(w, http.StatusServiceUnavailable, "Secrets are unavailable.")
		return
	}
	var wire struct{ Request domain.Request }
	r.Body = http.MaxBytesReader(w, r.Body, 512<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if decoder.Decode(&wire) != nil || decoder.Decode(new(any)) != io.EOF {
		h.writeAPIError(w, http.StatusBadRequest, "Invalid request.")
		return
	}
	events, err := app.ExecuteWeb(r.Context(), sessionToken(r), r.PathValue("slug"), wire.Request)
	if err != nil {
		status := http.StatusForbidden
		switch {
		case errors.Is(err, domain.ErrInvalid):
			status = http.StatusBadRequest
		case errors.Is(err, domain.ErrConflict):
			status = http.StatusConflict
		case errors.Is(err, web.ErrUnauthorized):
			status = http.StatusUnauthorized
		case errors.Is(err, web.ErrNotFound):
			status = http.StatusNotFound
		case errors.Is(err, domain.ErrDenied), errors.Is(err, web.ErrForbidden):
			status = http.StatusForbidden
		default:
			status = http.StatusServiceUnavailable
		}
		h.writeAPIError(w, status, "Could not access project secrets.")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(struct {
		Events []domain.Event `json:"events"`
	}{events})
}

func (h *webHandler) requestSecretAccess(w http.ResponseWriter, r *http.Request) {
	if !h.ready(w) {
		return
	}
	if _, ok := h.postForm(w, r); !ok {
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
	err = h.app.RequestSecretAccess(r.Context(), auth.User.ID, slug)
	switch {
	case err == nil:
		http.Redirect(w, r, "/projects/"+url.PathEscape(slug)+"#secrets", http.StatusSeeOther)
	case errors.Is(err, web.ErrConflict):
		h.renderProject(w, r, http.StatusConflict, auth, slug, "This account already has secret access.")
	case errors.Is(err, web.ErrForbidden):
		h.errorPage(w, http.StatusForbidden, "Not allowed", "Only an active project member without a key grant can request access.")
	case errors.Is(err, web.ErrNotFound):
		h.errorPage(w, http.StatusNotFound, "Project not found", "This project is unavailable.")
	default:
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
	}
}
