package identity

import (
	"context"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/moin84/sealr/backend/internal/apperr"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/store"
)

const maxNameChars = 100

var (
	// 400, not 401: the caller is logged in, and clients treat 401 as an
	// expired session.
	errWrongPassword = apperr.Invalid("current password is incorrect")
	errEmailTaken    = apperr.Conflict("this email is already used by another account")
)

// CleanName trims a display name and rejects empty, overlong or control
// characters.
func CleanName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" || utf8.RuneCountInString(name) > maxNameChars {
		return "", apperr.Invalid("name must be 1 to %d characters", maxNameChars)
	}
	if strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return "", apperr.Invalid("name contains invalid characters")
	}
	return name, nil
}

// UpdateName changes the caller's display name.
func (s *Service) UpdateName(ctx context.Context, user dbq.User, raw string) (dbq.User, error) {
	name, err := CleanName(raw)
	if err != nil {
		return dbq.User{}, err
	}
	updated, err := s.store.UpdateUserName(ctx, dbq.UpdateUserNameParams{ID: user.ID, Name: name})
	if err != nil {
		return dbq.User{}, err
	}
	s.audit.RecordBy(ctx, user, "account.name_changed", name)
	return updated, nil
}

// ChangeEmail moves the caller to a new, unused email after re-checking
// their password. Emails are unique regardless of case.
func (s *Service) ChangeEmail(ctx context.Context, user dbq.User, rawEmail, currentPassword string) (dbq.User, error) {
	email, err := NormalizeEmail(rawEmail)
	if err != nil {
		return dbq.User{}, err
	}
	if err := s.checkPassword(ctx, user, currentPassword, errWrongPassword); err != nil {
		return dbq.User{}, err
	}
	if strings.EqualFold(email, user.Email) {
		return user, nil
	}
	updated, err := s.store.UpdateUserEmail(ctx, dbq.UpdateUserEmailParams{ID: user.ID, Email: email})
	if store.IsUniqueViolation(err) {
		return dbq.User{}, errEmailTaken
	}
	if err != nil {
		return dbq.User{}, err
	}
	s.audit.RecordBy(ctx, user, "account.email_changed", user.Email+" -> "+email)
	return updated, nil
}

// ChangePassword sets a new password after re-checking the current one, and
// signs out every other session of the caller.
func (s *Service) ChangePassword(ctx context.Context, sess *Session, currentPassword, newPassword string) error {
	user := sess.User
	if err := s.checkPassword(ctx, user, currentPassword, errWrongPassword); err != nil {
		return err
	}
	if currentPassword == newPassword {
		return apperr.Invalid("the new password must differ from the current one")
	}
	hash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return err
	}
	err = s.store.InTx(ctx, func(q *dbq.Queries) error {
		if err := q.UpdateUserPassword(ctx, dbq.UpdateUserPasswordParams{ID: user.ID, PasswordHash: hash}); err != nil {
			return err
		}
		_, err := q.DeleteOtherSessions(ctx, dbq.DeleteOtherSessionsParams{UserID: user.ID, ID: sess.ID})
		return err
	})
	if err != nil {
		return err
	}
	s.audit.RecordBy(ctx, user, "account.password_changed", "")
	return nil
}
