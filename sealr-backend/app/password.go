package app

import (
	"context"
	"database/sql"

	"sealr/backend/internal/modules/accounts/api"
	"sealr/backend/internal/modules/authentication/api"
	"sealr/backend/internal/platform/database"
	"sealr/backend/protocol/web"
)

// PasswordChangeStart begins an OPAQUE credential rotation. The current login
// proves the existing password and the new registration produces the replacement
// credential; both challenges are returned to the client for a single finish.
func (a application) PasswordChangeStart(ctx context.Context, userID string, input web.PasswordChangeStart) (web.PasswordChangeChallenge, error) {
	account, err := accounts.FindByID(ctx, a.db, userID)
	if err != nil {
		return web.PasswordChangeChallenge{}, err
	}
	if len(account.OpaqueRecord) == 0 {
		return web.PasswordChangeChallenge{}, web.ErrInvalid
	}
	credential := authentication.OpaqueCredential{
		ID:                 account.ID,
		ClientIdentity:     account.Email,
		RegistrationRecord: account.OpaqueRecord,
	}
	loginToken, loginResponse, err := a.opaque.LoginStart(credential, input.CurrentLoginRequest)
	if err != nil {
		return web.PasswordChangeChallenge{}, web.ErrInvalid
	}
	registrationResponse, err := a.opaque.RegistrationResponse(account.ID, input.NewRegistrationRequest)
	if err != nil {
		return web.PasswordChangeChallenge{}, web.ErrInvalid
	}
	return web.PasswordChangeChallenge{
		LoginToken:           loginToken,
		LoginResponse:        loginResponse,
		RegistrationResponse: registrationResponse,
	}, nil
}

// PasswordChangeFinish verifies the current password, validates the replacement
// record, and atomically rotates the stored credential and identity. Other
// sessions are revoked; the current session stays active.
func (a application) PasswordChangeFinish(ctx context.Context, userID, sessionToken string, input web.PasswordChangeFinish) error {
	accountID, err := a.opaque.LoginFinish(input.LoginToken, input.LoginFinishRequest)
	if err != nil || accountID != userID {
		return web.ErrUnauthorized
	}
	record, err := a.opaque.ValidateRegistrationRecord(input.RegistrationRecord)
	if err != nil || len(input.EncryptedIdentity) == 0 {
		return web.ErrInvalid
	}
	return database.Within(ctx, a.db, func(tx *sql.Tx) error {
		if err := accounts.In(tx).UpdateCredential(ctx, userID, record, input.EncryptedIdentity); err != nil {
			return err
		}
		return accounts.In(tx).DeleteOtherSessions(ctx, userID, accounts.HashToken(sessionToken))
	})
}
