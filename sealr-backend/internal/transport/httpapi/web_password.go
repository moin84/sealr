package httpapi

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"

	"sealr/backend/protocol/web"
)

func (h *webHandler) passwordStart(w http.ResponseWriter, r *http.Request) {
	if !h.opaqueReady(w, r) {
		return
	}
	auth, err := h.auth(r)
	if errors.Is(err, web.ErrUnauthorized) {
		h.writeAPIError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	if err != nil {
		h.writeAPIError(w, http.StatusServiceUnavailable, "Service unavailable.")
		return
	}
	var wire struct {
		CurrentLoginRequest    string
		NewRegistrationRequest string
	}
	if !h.decodeAPI(w, r, &wire) {
		return
	}
	currentRequest, err := decodeOpaqueWire(wire.CurrentLoginRequest)
	if err != nil {
		h.writeAPIError(w, http.StatusBadRequest, "Invalid request.")
		return
	}
	newRequest, err := decodeOpaqueWire(wire.NewRegistrationRequest)
	if err != nil {
		h.writeAPIError(w, http.StatusBadRequest, "Invalid request.")
		return
	}
	challenge, err := h.opaque.PasswordChangeStart(r.Context(), auth.User.ID, web.PasswordChangeStart{
		CurrentLoginRequest:    currentRequest,
		NewRegistrationRequest: newRequest,
	})
	if err != nil {
		h.writeAPIError(w, http.StatusBadRequest, "Could not start the password change.")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(struct {
		LoginToken           string `json:"loginToken"`
		LoginResponse        string `json:"loginResponse"`
		RegistrationResponse string `json:"registrationResponse"`
	}{
		LoginToken:           challenge.LoginToken,
		LoginResponse:        base64.RawURLEncoding.EncodeToString(challenge.LoginResponse),
		RegistrationResponse: base64.RawURLEncoding.EncodeToString(challenge.RegistrationResponse),
	})
}

func (h *webHandler) passwordFinish(w http.ResponseWriter, r *http.Request) {
	if !h.opaqueReady(w, r) {
		return
	}
	auth, err := h.auth(r)
	if errors.Is(err, web.ErrUnauthorized) {
		h.writeAPIError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	if err != nil {
		h.writeAPIError(w, http.StatusServiceUnavailable, "Service unavailable.")
		return
	}
	var wire struct {
		LoginToken         string
		LoginFinishRequest string
		RegistrationRecord string
		EncryptedIdentity  string
	}
	if !h.decodeAPI(w, r, &wire) {
		return
	}
	loginRequest, err := decodeOpaqueWire(wire.LoginFinishRequest)
	if err != nil {
		h.writeAPIError(w, http.StatusBadRequest, "Invalid request.")
		return
	}
	record, err := decodeOpaqueWire(wire.RegistrationRecord)
	if err != nil {
		h.writeAPIError(w, http.StatusBadRequest, "Invalid request.")
		return
	}
	identity, err := decodeIdentityWire(wire.EncryptedIdentity)
	if err != nil {
		h.writeAPIError(w, http.StatusBadRequest, "Invalid request.")
		return
	}
	err = h.opaque.PasswordChangeFinish(r.Context(), auth.User.ID, sessionToken(r), web.PasswordChangeFinish{
		LoginToken:         wire.LoginToken,
		LoginFinishRequest: loginRequest,
		RegistrationRecord: record,
		EncryptedIdentity:  identity,
	})
	switch {
	case errors.Is(err, web.ErrUnauthorized):
		h.writeAPIError(w, http.StatusUnauthorized, "Current password is incorrect or the change expired.")
	case errors.Is(err, web.ErrInvalid):
		h.writeAPIError(w, http.StatusBadRequest, "Could not update the password.")
	case err != nil:
		h.writeAPIError(w, http.StatusServiceUnavailable, "Service unavailable.")
	default:
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	}
}

func decodeIdentityWire(value string) ([]byte, error) {
	for _, encoding := range []*base64.Encoding{
		base64.StdEncoding,
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	} {
		if decoded, err := encoding.DecodeString(value); err == nil {
			return decoded, nil
		}
	}
	return nil, errors.New("invalid base64")
}
