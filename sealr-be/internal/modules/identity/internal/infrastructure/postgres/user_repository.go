package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"sealr/internal/modules/identity/internal/domain"
	"sealr/internal/platform/database"
)

// Constraint names from the migrations, mapped to domain errors.
const (
	constraintEmail           = "users_email_key"
	constraintSingleSuperUser = "users_single_super_admin"
)

const selectUser = `
	SELECT id::text, email, password_hash, is_super_admin, created_at, updated_at
	FROM identity.users`

// UserRepository stores users in identity.users.
type UserRepository struct {
	db *database.DB
}

func NewUserRepository(db *database.DB) *UserRepository { return &UserRepository{db: db} }

func (r *UserRepository) FindSuperAdmin(ctx context.Context) (*domain.User, error) {
	return r.findSuperAdmin(ctx, selectUser+` WHERE is_super_admin`)
}

func (r *UserRepository) LockSuperAdmin(ctx context.Context) (*domain.User, error) {
	return r.findSuperAdmin(ctx, selectUser+` WHERE is_super_admin FOR UPDATE`)
}

func (r *UserRepository) findSuperAdmin(ctx context.Context, sql string) (*domain.User, error) {
	q, err := r.db.Querier(ctx)
	if err != nil {
		return nil, err
	}
	var (
		u     domain.User
		email string
	)
	err = q.QueryRow(ctx, sql).Scan(&u.ID, &email, &u.PasswordHash, &u.SuperAdmin, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrSuperAdminNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("load super admin: %w", err)
	}
	u.Email = domain.Email(email) // validated on write
	return &u, nil
}

func (r *UserRepository) Create(ctx context.Context, u *domain.User) error {
	q, err := r.db.Querier(ctx)
	if err != nil {
		return err
	}
	err = q.QueryRow(ctx, `
		INSERT INTO identity.users (email, password_hash, is_super_admin)
		VALUES ($1, $2, $3)
		RETURNING id::text, created_at, updated_at`,
		u.Email.String(), u.PasswordHash, u.SuperAdmin).
		Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)
	return mapWriteError("create user", err)
}

func (r *UserRepository) Update(ctx context.Context, u *domain.User) error {
	q, err := r.db.Querier(ctx)
	if err != nil {
		return err
	}
	err = q.QueryRow(ctx, `
		UPDATE identity.users
		SET email = $2, password_hash = $3, updated_at = now()
		WHERE id = $1::uuid
		RETURNING updated_at`,
		u.ID, u.Email.String(), u.PasswordHash).
		Scan(&u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrSuperAdminNotFound
	}
	return mapWriteError("update user", err)
}

func mapWriteError(op string, err error) error {
	switch {
	case err == nil:
		return nil
	case database.IsUniqueViolation(err, constraintEmail):
		return domain.ErrEmailTaken
	case database.IsUniqueViolation(err, constraintSingleSuperUser):
		return domain.ErrSuperAdminExists
	default:
		return fmt.Errorf("%s: %w", op, err)
	}
}
