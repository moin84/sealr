package identity

import (
	"context"
	"net/mail"
	"strings"

	"github.com/google/uuid"

	"github.com/moin84/sealr/backend/internal/apperr"
	"github.com/moin84/sealr/backend/internal/auth"
	"github.com/moin84/sealr/backend/internal/db/dbq"
)

var errAlreadySetUp = apperr.Conflict("this instance is already set up")

type SetupInput struct {
	Code             string
	Email            string
	Name             string
	Password         string
	OrganizationName string
}

// VerifySetupCode checks the super admin code in constant time.
func (s *Service) VerifySetupCode(ctx context.Context, code string) error {
	if s.Initialized() {
		return errAlreadySetUp
	}
	if !auth.EqualSecret(code, s.settings.SuperAdminCode) {
		s.audit.Record(ctx, nil, "setup.code_rejected", "")
		return apperr.Unauthorized("wrong code, check again")
	}
	return nil
}

// Setup creates the organization and the super admin. It can succeed only
// once: the organization row has a fixed id and only one super admin may
// exist, so concurrent attempts cannot both win.
func (s *Service) Setup(ctx context.Context, in SetupInput) (dbq.User, error) {
	if err := s.VerifySetupCode(ctx, in.Code); err != nil {
		return dbq.User{}, err
	}
	email, err := NormalizeEmail(in.Email)
	if err != nil {
		return dbq.User{}, err
	}
	org := strings.TrimSpace(in.OrganizationName)
	if org == "" {
		return dbq.User{}, apperr.Invalid("organization name is required")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = strings.Split(email, "@")[0]
	}
	hash, err := s.hasher.Hash(in.Password)
	if err != nil {
		return dbq.User{}, err
	}

	var user dbq.User
	err = s.store.InTx(ctx, func(q *dbq.Queries) error {
		if done, err := q.IsInitialized(ctx); err != nil || done {
			return firstErr(err, errAlreadySetUp)
		}
		if err := q.CreateOrganization(ctx, org); err != nil {
			return err
		}
		user, err = q.CreateUser(ctx, dbq.CreateUserParams{
			ID: uuid.New(), Email: email, Name: name, PasswordHash: hash, IsSuperAdmin: true,
		})
		return err
	})
	if err != nil {
		if _, ok := apperr.As(err); !ok {
			return dbq.User{}, errAlreadySetUp
		}
		return dbq.User{}, err
	}
	s.initialized.Store(true)
	s.audit.RecordBy(ctx, user, "setup.complete", org)
	return user, nil
}

// NormalizeEmail validates and lowercases a bare email address.
func NormalizeEmail(raw string) (string, error) {
	addr, err := mail.ParseAddress(strings.TrimSpace(raw))
	if err != nil || addr.Name != "" {
		return "", apperr.Invalid("invalid email address")
	}
	return strings.ToLower(addr.Address), nil
}

func firstErr(errs ...error) error {
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}
