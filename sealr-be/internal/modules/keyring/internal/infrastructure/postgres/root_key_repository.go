package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"sealr/internal/modules/keyring/internal/domain"
	"sealr/internal/platform/database"
)

// RootKeyRepository stores the singleton keyring row in keyring.root_key.
type RootKeyRepository struct {
	db *database.DB
}

func NewRootKeyRepository(db *database.DB) *RootKeyRepository { return &RootKeyRepository{db: db} }

func (r *RootKeyRepository) Get(ctx context.Context) (domain.Keyring, error) {
	q, err := r.db.Querier(ctx)
	if err != nil {
		return domain.Keyring{}, err
	}
	var k domain.Keyring
	err = q.QueryRow(ctx, `
		SELECT version, kdf, kdf_salt, wrapped_root_key
		FROM keyring.root_key WHERE id = 1`).
		Scan(&k.Version, &k.KDF, &k.KDFSalt, &k.WrappedRootKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Keyring{}, domain.ErrNotInitialized
	}
	if err != nil {
		return domain.Keyring{}, fmt.Errorf("load keyring: %w", err)
	}
	return k, nil
}

func (r *RootKeyRepository) Create(ctx context.Context, k domain.Keyring) error {
	q, err := r.db.Querier(ctx)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx, `
		INSERT INTO keyring.root_key (id, version, kdf, kdf_salt, wrapped_root_key)
		VALUES (1, $1, $2, $3, $4)`,
		k.Version, k.KDF, k.KDFSalt, k.WrappedRootKey)
	if database.IsUniqueViolation(err, "root_key_pkey") {
		return domain.ErrAlreadyInitialized
	}
	if err != nil {
		return fmt.Errorf("store keyring: %w", err)
	}
	return nil
}
