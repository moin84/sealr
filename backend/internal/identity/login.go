package identity

import (
	"context"
	"strings"
	"time"

	"github.com/moin84/sealr/backend/internal/apperr"
	"github.com/moin84/sealr/backend/internal/auth"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/store"
)

var errInvalidLogin = apperr.Unauthorized("invalid email or password")

// Login checks credentials. Unknown emails cost the same as wrong passwords,
// and an account locks after too many consecutive failures (see Settings).
func (s *Service) Login(ctx context.Context, email, password string) (dbq.User, error) {
	user, err := s.store.GetUserByEmail(ctx, strings.TrimSpace(email))
	if store.IsNoRows(err) {
		s.hasher.Burn(password)
		s.audit.Record(ctx, nil, "login.failed", email)
		return dbq.User{}, errInvalidLogin
	}
	if err != nil {
		return dbq.User{}, err
	}
	if user.LockedUntil != nil && user.LockedUntil.After(time.Now()) {
		s.hasher.Burn(password)
		return dbq.User{}, apperr.RateLimited("too many failed attempts; try again later")
	}
	ok, err := auth.VerifyPassword(password, user.PasswordHash)
	if err != nil {
		return dbq.User{}, err
	}
	if !ok {
		return dbq.User{}, s.recordFailure(ctx, user)
	}
	if user.FailedLogins != 0 || user.LockedUntil != nil {
		if err := s.store.SetLoginFailures(ctx, dbq.SetLoginFailuresParams{ID: user.ID}); err != nil {
			return dbq.User{}, err
		}
	}
	return user, nil
}

func (s *Service) recordFailure(ctx context.Context, user dbq.User) error {
	failed := user.FailedLogins + 1
	var lockedUntil *time.Time
	if failed >= s.settings.MaxFailedLogins {
		t := time.Now().Add(s.settings.LockoutDuration)
		lockedUntil, failed = &t, 0
		s.audit.RecordBy(ctx, user, "login.locked", user.Email)
	}
	err := s.store.SetLoginFailures(ctx, dbq.SetLoginFailuresParams{ID: user.ID, FailedLogins: failed, LockedUntil: lockedUntil})
	if err != nil {
		return err
	}
	s.audit.RecordBy(ctx, user, "login.failed", user.Email)
	return errInvalidLogin
}
