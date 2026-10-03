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
	if err := s.checkPassword(ctx, user, password, errInvalidLogin); err != nil {
		return dbq.User{}, err
	}
	return user, nil
}

// checkPassword verifies a known user's password and enforces the lockout.
// A mismatch is recorded as a failed attempt and returns wrong.
func (s *Service) checkPassword(ctx context.Context, user dbq.User, password string, wrong error) error {
	if user.LockedUntil != nil && user.LockedUntil.After(time.Now()) {
		s.hasher.Burn(password)
		return apperr.RateLimited("too many failed attempts; try again later")
	}
	ok, err := auth.VerifyPassword(password, user.PasswordHash)
	if err != nil {
		return err
	}
	if !ok {
		return s.recordFailure(ctx, user, wrong)
	}
	if user.FailedLogins != 0 || user.LockedUntil != nil {
		return s.store.SetLoginFailures(ctx, dbq.SetLoginFailuresParams{ID: user.ID})
	}
	return nil
}

func (s *Service) recordFailure(ctx context.Context, user dbq.User, wrong error) error {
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
	return wrong
}
