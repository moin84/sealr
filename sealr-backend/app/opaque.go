package app

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"errors"
	"os"
	"sealr/backend/internal/modules/accounts/api"
	"sealr/backend/internal/modules/authentication/api"
	identitymodule "sealr/backend/internal/modules/identity/api"
	"sealr/backend/internal/modules/workspace/api"
	"sealr/backend/internal/platform/database"
	"sealr/backend/protocol/identity"
	"sealr/backend/protocol/web"
	"time"
)

func (a application) OpaqueRegistrationStart(ctx context.Context, input web.OpaqueRegistrationStart) (web.OpaqueRegistrationChallenge, error) {
	if a.opaque == nil {
		return web.OpaqueRegistrationChallenge{}, web.ErrNotConfigured
	}
	email, err := accounts.NormalizeEmail(input.Email)
	if err != nil {
		return web.OpaqueRegistrationChallenge{}, web.ErrInvalid
	}
	if _, err = accounts.FindByEmail(ctx, a.db, email); err == nil {
		return web.OpaqueRegistrationChallenge{}, web.ErrEmailExists
	} else if !errors.Is(err, web.ErrNotFound) {
		return web.OpaqueRegistrationChallenge{}, err
	}
	if _, _, err = a.registrationRole(ctx, email, input.MasterKey, input.InviteCode); err != nil {
		return web.OpaqueRegistrationChallenge{}, err
	}
	if _, err = accounts.NormalizeName(input.Name); err != nil {
		return web.OpaqueRegistrationChallenge{}, err
	}
	id, err := accounts.NewID()
	if err != nil {
		return web.OpaqueRegistrationChallenge{}, err
	}
	response, err := a.opaque.RegistrationResponse(id, input.Request)
	if err != nil {
		return web.OpaqueRegistrationChallenge{}, web.ErrInvalid
	}
	return web.OpaqueRegistrationChallenge{AccountID: id, Response: response}, nil
}

func (a application) OpaqueRegistrationFinish(ctx context.Context, input web.OpaqueRegistrationFinish) (web.OpaqueRegistrationResult, web.Auth, error) {
	if a.opaque == nil {
		return web.OpaqueRegistrationResult{}, web.Auth{}, web.ErrNotConfigured
	}
	name, err := accounts.NormalizeName(input.Name)
	if err != nil {
		return web.OpaqueRegistrationResult{}, web.Auth{}, err
	}
	email, err := accounts.NormalizeEmail(input.Email)
	if err != nil || len(input.AccountID) < 16 || len(input.AccountID) > 128 ||
		len(input.EncryptedIdentity) < 64 || len(input.EncryptedIdentity) > 2048 {
		return web.OpaqueRegistrationResult{}, web.Auth{}, web.ErrInvalid
	}
	if _, _, err := identity.Parse(input.IdentityID); err != nil {
		return web.OpaqueRegistrationResult{}, web.Auth{}, web.ErrInvalid
	}
	record, err := a.opaque.ValidateRegistrationRecord(input.Record)
	if err != nil {
		return web.OpaqueRegistrationResult{}, web.Auth{}, web.ErrInvalid
	}
	role, _, err := a.registrationRole(ctx, email, input.MasterKey, input.InviteCode)
	if err != nil {
		return web.OpaqueRegistrationResult{}, web.Auth{}, err
	}
	token, csrf, tokenHash, err := newBrowserSession()
	if err != nil {
		return web.OpaqueRegistrationResult{}, web.Auth{}, err
	}
	now := time.Now()
	account := accounts.Account{ID: input.AccountID, Name: name, Email: email, Role: role,
		PasswordHash: "", IdentityID: input.IdentityID, OpaqueRecord: record,
		EncryptedIdentity: input.EncryptedIdentity}
	err = database.Within(ctx, a.db, func(tx *sql.Tx) error {
		store := accounts.In(tx)
		if role == web.RoleSuperAdmin {
			if err := store.LockSetup(ctx); err != nil {
				return err
			}
			count, err := store.Count(ctx)
			if err != nil {
				return err
			}
			if count != 0 || !a.validMasterKey(input.MasterKey) {
				return web.ErrSetupClosed
			}
		} else {
			inv, err := workspace.In(tx).LockInvitation(ctx, input.InviteCode)
			if err != nil {
				return err
			}
			if inv.Email != email {
				return web.ErrForbidden
			}
			if err := store.InsertUser(ctx, account); err != nil {
				return err
			}
			if err := identitymodule.In(tx).Enable(ctx, account.IdentityID); err != nil {
				return err
			}
			if err := workspace.In(tx).AcceptInvitation(ctx, inv, account.ID); err != nil {
				return err
			}
			return store.CreateSession(ctx, tokenHash, account.ID, csrf, now.Add(accounts.SessionTTL), now)
		}
		if err := store.InsertUser(ctx, account); err != nil {
			return err
		}
		if err := identitymodule.In(tx).Enable(ctx, account.IdentityID); err != nil {
			return err
		}
		return store.CreateSession(ctx, tokenHash, account.ID, csrf, now.Add(accounts.SessionTTL), now)
	})
	if err != nil {
		return web.OpaqueRegistrationResult{}, web.Auth{}, err
	}
	return web.OpaqueRegistrationResult{User: webUser(account)}, web.Auth{Token: token, CSRF: csrf, User: webUser(account)}, nil
}

func (a application) OpaqueLoginStart(ctx context.Context, input web.OpaqueLoginStart) (web.OpaqueLoginChallenge, error) {
	if a.opaque == nil {
		return web.OpaqueLoginChallenge{}, web.ErrNotConfigured
	}
	email, err := accounts.NormalizeEmail(input.Email)
	if err != nil {
		return web.OpaqueLoginChallenge{}, web.ErrUnauthorized
	}
	account, err := accounts.FindByEmail(ctx, a.db, email)
	credential := authentication.OpaqueCredential{ClientIdentity: email}
	if err == nil && len(account.OpaqueRecord) > 0 {
		credential.ID = account.ID
		credential.ClientIdentity = email
		credential.RegistrationRecord = account.OpaqueRecord
	} else if err != nil && !errors.Is(err, web.ErrNotFound) {
		return web.OpaqueLoginChallenge{}, err
	}
	token, response, err := a.opaque.LoginStart(credential, input.Request)
	if err != nil {
		return web.OpaqueLoginChallenge{}, web.ErrInvalid
	}
	return web.OpaqueLoginChallenge{Token: token, Response: response}, nil
}

func (a application) OpaqueLoginFinish(ctx context.Context, input web.OpaqueLoginFinish) (web.OpaqueLoginResult, web.Auth, error) {
	if a.opaque == nil {
		return web.OpaqueLoginResult{}, web.Auth{}, web.ErrNotConfigured
	}
	id, err := a.opaque.LoginFinish(input.Token, input.Request)
	if err != nil || id == "" {
		return web.OpaqueLoginResult{}, web.Auth{}, web.ErrUnauthorized
	}
	account, err := accounts.FindByID(ctx, a.db, id)
	if err != nil || account.IdentityID == "" || len(account.EncryptedIdentity) == 0 {
		return web.OpaqueLoginResult{}, web.Auth{}, web.ErrUnauthorized
	}
	token, csrf, tokenHash, err := newBrowserSession()
	if err != nil {
		return web.OpaqueLoginResult{}, web.Auth{}, err
	}
	now := time.Now()
	if err := database.Within(ctx, a.db, func(tx *sql.Tx) error {
		return accounts.In(tx).CreateSession(ctx, tokenHash, id, csrf, now.Add(accounts.SessionTTL), now)
	}); err != nil {
		return web.OpaqueLoginResult{}, web.Auth{}, err
	}
	result := web.OpaqueLoginResult{User: webUser(account), IdentityID: account.IdentityID, CSRF: csrf,
		EncryptedIdentity: account.EncryptedIdentity}
	return result, web.Auth{Token: token, CSRF: csrf, User: webUser(account)}, nil
}

func (a application) registrationRole(ctx context.Context, email, masterKey, inviteCode string) (string, web.InviteInfo, error) {
	setup, err := accounts.HasUsers(ctx, a.db)
	if err != nil {
		return "", web.InviteInfo{}, err
	}
	if !setup {
		if inviteCode != "" || !a.validMasterKey(masterKey) {
			return "", web.InviteInfo{}, web.ErrMasterKey
		}
		return web.RoleSuperAdmin, web.InviteInfo{}, nil
	}
	if inviteCode == "" {
		return "", web.InviteInfo{}, web.ErrForbidden
	}
	invite, err := workspace.FindInvitation(ctx, a.db, inviteCode)
	if err != nil {
		return "", web.InviteInfo{}, err
	}
	if invite.Email != email {
		return "", web.InviteInfo{}, web.ErrForbidden
	}
	return web.RoleUser, invite, nil
}

func (a application) validMasterKey(value string) bool {
	expected := os.Getenv("SEALR_MASTER_KEY")
	return expected != "" && len(value) == len(expected) && subtle.ConstantTimeCompare([]byte(value), []byte(expected)) == 1
}
