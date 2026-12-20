package httpapi

import (
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sealr/backend/protocol/web"
)

func (h *webHandler) opaqueReady(w http.ResponseWriter, r *http.Request) bool {
	if h.opaque == nil {
		h.writeAPIError(w, http.StatusServiceUnavailable, "Secure sign-in is not configured.")
		return false
	}
	cookie, err := r.Cookie(csrfCookie)
	if err != nil || len(cookie.Value) < 40 || len(r.Header.Get("X-CSRF-Token")) != len(cookie.Value) ||
		subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(cookie.Value)) != 1 {
		h.writeAPIError(w, http.StatusForbidden, "Request expired. Reload and try again.")
		return false
	}
	return true
}

func (h *webHandler) decodeAPI(w http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if decoder.Decode(target) != nil || decoder.Decode(new(any)) != io.EOF {
		h.writeAPIError(w, http.StatusBadRequest, "Invalid request.")
		return false
	}
	return true
}

func (h *webHandler) writeAPIError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func (h *webHandler) opaqueRegistrationStart(w http.ResponseWriter, r *http.Request) {
	if !h.opaqueReady(w, r) {
		return
	}
	var wire struct{ Email, Name, MasterKey, InviteCode, Request string }
	if !h.decodeAPI(w, r, &wire) {
		return
	}
	request, err := decodeOpaqueWire(wire.Request)
	if err != nil {
		h.writeAPIError(w, http.StatusBadRequest, "Invalid request.")
		return
	}
	input := web.OpaqueRegistrationStart{Email: wire.Email, Name: wire.Name, MasterKey: wire.MasterKey, InviteCode: wire.InviteCode, Request: request}
	challenge, err := h.opaque.OpaqueRegistrationStart(r.Context(), input)
	if err != nil {
		h.writeAPIError(w, opaqueStatus(err), "Could not start secure account setup.")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(struct{ AccountID, Response string }{challenge.AccountID, base64.RawURLEncoding.EncodeToString(challenge.Response)})
}

func (h *webHandler) opaqueRegistrationFinish(w http.ResponseWriter, r *http.Request) {
	if !h.opaqueReady(w, r) {
		return
	}
	var wire struct{ AccountID, Email, Name, MasterKey, InviteCode, IdentityID, Record, EncryptedIdentity string }
	if !h.decodeAPI(w, r, &wire) {
		return
	}
	record, recordErr := decodeOpaqueWire(wire.Record)
	identityBundle, bundleErr := base64.StdEncoding.DecodeString(wire.EncryptedIdentity)
	if recordErr != nil || bundleErr != nil {
		h.writeAPIError(w, http.StatusBadRequest, "Invalid request.")
		return
	}
	input := web.OpaqueRegistrationFinish{AccountID: wire.AccountID, Email: wire.Email, Name: wire.Name,
		MasterKey: wire.MasterKey, InviteCode: wire.InviteCode, IdentityID: wire.IdentityID,
		Record: record, EncryptedIdentity: identityBundle}
	result, auth, err := h.opaque.OpaqueRegistrationFinish(r.Context(), input)
	if err != nil {
		h.writeAPIError(w, opaqueStatus(err), "Could not create the account. Check the invitation or setup key and try again.")
		return
	}
	setSession(w, r, auth.Token)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(result)
}

func (h *webHandler) opaqueLoginStart(w http.ResponseWriter, r *http.Request) {
	if !h.opaqueReady(w, r) {
		return
	}
	var wire struct{ Email, Request string }
	if !h.decodeAPI(w, r, &wire) {
		return
	}
	request, decodeErr := decodeOpaqueWire(wire.Request)
	if decodeErr != nil {
		h.writeAPIError(w, http.StatusBadRequest, "Invalid request.")
		return
	}
	input := web.OpaqueLoginStart{Email: wire.Email, Request: request}
	challenge, err := h.opaque.OpaqueLoginStart(r.Context(), input)
	if err != nil {
		h.writeAPIError(w, http.StatusUnauthorized, "Invalid email or password.")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(struct{ Token, Response string }{challenge.Token, base64.RawURLEncoding.EncodeToString(challenge.Response)})
}

func (h *webHandler) opaqueLoginFinish(w http.ResponseWriter, r *http.Request) {
	if !h.opaqueReady(w, r) {
		return
	}
	var wire struct{ Token, Request string }
	if !h.decodeAPI(w, r, &wire) {
		return
	}
	request, decodeErr := decodeOpaqueWire(wire.Request)
	if decodeErr != nil {
		h.writeAPIError(w, http.StatusBadRequest, "Invalid request.")
		return
	}
	input := web.OpaqueLoginFinish{Token: wire.Token, Request: request}
	result, auth, err := h.opaque.OpaqueLoginFinish(r.Context(), input)
	if err != nil {
		h.writeAPIError(w, http.StatusUnauthorized, "Invalid email or password.")
		return
	}
	setSession(w, r, auth.Token)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(result)
}

func decodeOpaqueWire(value string) ([]byte, error) {
	if decoded, err := base64.RawURLEncoding.DecodeString(value); err == nil {
		return decoded, nil
	}
	if decoded, err := base64.RawStdEncoding.DecodeString(value); err == nil {
		return decoded, nil
	}
	return base64.StdEncoding.DecodeString(value)
}

func opaqueStatus(err error) int {
	switch {
	case errors.Is(err, web.ErrInvalid):
		return http.StatusBadRequest
	case errors.Is(err, web.ErrUnauthorized), errors.Is(err, web.ErrMasterKey), errors.Is(err, web.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, web.ErrEmailExists), errors.Is(err, web.ErrSetupClosed), errors.Is(err, web.ErrConflict):
		return http.StatusConflict
	case errors.Is(err, web.ErrNotConfigured):
		return http.StatusServiceUnavailable
	default:
		return http.StatusServiceUnavailable
	}
}
