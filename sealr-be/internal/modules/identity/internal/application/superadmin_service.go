package application

import (
	"context"
	"errors"
	"fmt"

	"sealr/internal/modules/audit"
	"sealr/internal/modules/identity/internal/domain"
	"sealr/internal/modules/keyring"
)

var errActorRequired = errors.New("actor is required")

// SuperAdminService implements the super admin use cases.
type SuperAdminService struct {
	users   UserRepository
	hasher  PasswordHasher
	keyring Keyring
	audit   AuditLog
	tx      TxManager
}

func NewSuperAdminService(users UserRepository, hasher PasswordHasher, kr Keyring, al AuditLog, tx TxManager) *SuperAdminService {
	return &SuperAdminService{users: users, hasher: hasher, keyring: kr, audit: al, tx: tx}
}

// Get returns the super admin or domain.ErrSuperAdminNotFound.
func (s *SuperAdminService) Get(ctx context.Context) (SuperAdmin, error) {
	u, err := s.users.FindSuperAdmin(ctx)
	if err != nil {
		return SuperAdmin{}, err
	}
	return toView(u), nil
}

// VerifyMasterKey checks mk against the keyring. It lets interactive callers
// fail fast before collecting the rest of the input; Create and Update
// verify again regardless.
func (s *SuperAdminService) VerifyMasterKey(ctx context.Context, mk keyring.MasterKey) error {
	return s.keyring.Verify(ctx, mk)
}

// Create creates the super admin and, on first run, the keyring, in one
// transaction with its audit event.
func (s *SuperAdminService) Create(ctx context.Context, cmd CreateSuperAdminCommand) (CreateSuperAdminResult, error) {
	if cmd.Actor == "" {
		return CreateSuperAdminResult{}, errActorRequired
	}
	email, err := domain.ParseEmail(cmd.Email)
	if err != nil {
		return CreateSuperAdminResult{}, err
	}
	if err := domain.ValidatePassword(cmd.Password); err != nil {
		return CreateSuperAdminResult{}, err
	}
	// Hash before opening the transaction: Argon2id is deliberately slow.
	hash, err := s.hasher.Hash(cmd.Password)
	if err != nil {
		return CreateSuperAdminResult{}, fmt.Errorf("hash password: %w", err)
	}
	user, err := domain.NewSuperAdmin(email, hash)
	if err != nil {
		return CreateSuperAdminResult{}, err
	}

	var keyringCreated bool
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if _, err := s.users.FindSuperAdmin(ctx); err == nil {
			return domain.ErrSuperAdminExists
		} else if !errors.Is(err, domain.ErrSuperAdminNotFound) {
			return err
		}
		if keyringCreated, err = s.keyring.EnsureInitialized(ctx, cmd.MasterKey); err != nil {
			return err
		}
		if err := s.users.Create(ctx, user); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Event{
			Actor:      cmd.Actor,
			Action:     ActionSuperAdminCreated,
			TargetType: auditTargetUser,
			TargetID:   user.ID,
			Details:    map[string]any{"email": user.Email.String(), "keyring_created": keyringCreated},
		})
	})
	if err != nil {
		return CreateSuperAdminResult{}, err
	}
	return CreateSuperAdminResult{SuperAdmin: toView(user), KeyringCreated: keyringCreated}, nil
}

// Update changes the super admin's email and/or password after verifying the
// master key. The change and its audit event commit atomically.
func (s *SuperAdminService) Update(ctx context.Context, cmd UpdateSuperAdminCommand) (UpdateSuperAdminResult, error) {
	if cmd.Actor == "" {
		return UpdateSuperAdminResult{}, errActorRequired
	}
	if err := s.keyring.Verify(ctx, cmd.MasterKey); err != nil {
		return UpdateSuperAdminResult{}, err
	}

	var newEmail *domain.Email
	if cmd.Email != nil {
		e, err := domain.ParseEmail(*cmd.Email)
		if err != nil {
			return UpdateSuperAdminResult{}, err
		}
		newEmail = &e
	}
	newHash, err := s.newPasswordHash(ctx, cmd.Password)
	if err != nil {
		return UpdateSuperAdminResult{}, err
	}

	var (
		result  UpdateSuperAdminResult
		changed []string
	)
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		user, err := s.users.LockSuperAdmin(ctx)
		if err != nil {
			return err
		}
		details := map[string]any{}
		previousEmail := user.Email
		if newEmail != nil && user.ChangeEmail(*newEmail) {
			changed = append(changed, FieldEmail)
			details["previous_email"] = previousEmail.String()
			details["email"] = user.Email.String()
		}
		if newHash != "" {
			user.ChangePasswordHash(newHash)
			changed = append(changed, FieldPassword)
		}
		result.SuperAdmin = toView(user)
		if len(changed) == 0 {
			return nil
		}
		details["changed"] = changed

		if err := s.users.Update(ctx, user); err != nil {
			return err
		}
		result.SuperAdmin = toView(user)
		return s.audit.Record(ctx, audit.Event{
			Actor:      cmd.Actor,
			Action:     ActionSuperAdminUpdated,
			TargetType: auditTargetUser,
			TargetID:   user.ID,
			Details:    details,
		})
	})
	if err != nil {
		return UpdateSuperAdminResult{}, err
	}
	result.Changed = changed
	return result, nil
}

// newPasswordHash validates pw, rejects reuse of the current password and
// hashes it. It returns "" when pw is nil (no password change requested).
func (s *SuperAdminService) newPasswordHash(ctx context.Context, pw []byte) (string, error) {
	if pw == nil {
		return "", nil
	}
	if err := domain.ValidatePassword(pw); err != nil {
		return "", err
	}
	current, err := s.users.FindSuperAdmin(ctx)
	if err != nil {
		return "", err
	}
	same, err := s.hasher.Verify(pw, current.PasswordHash)
	if err != nil {
		return "", fmt.Errorf("verify current password: %w", err)
	}
	if same {
		return "", domain.ErrPasswordUnchanged
	}
	hash, err := s.hasher.Hash(pw)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return hash, nil
}

func toView(u *domain.User) SuperAdmin {
	return SuperAdmin{ID: u.ID, Email: u.Email.String(), CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt}
}
