package accounts

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/lib/pq"

	"sealr/backend/protocol/web"
)

// Account is the persistence representation. PasswordHash never leaves the backend.
type Account struct {
	ID, Name, Email, Role, PasswordHash string
	IdentityID                          string
	OpaqueRecord, EncryptedIdentity     []byte
}

// SessionRecord joins an account with its active browser session.
type SessionRecord struct {
	Account
	CSRF      string
	ExpiresAt time.Time
}

type Store struct{ tx *sql.Tx }

func In(tx *sql.Tx) Store { return Store{tx: tx} }

func (s Store) IsSuperAdminIdentity(ctx context.Context, identityID string) (bool, error) {
	var exists bool
	err := s.tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM web_users WHERE identity_id=$1 AND role=$2)",
		identityID, web.RoleSuperAdmin).Scan(&exists)
	return exists, err
}

func HasUsers(ctx context.Context, db *sql.DB) (bool, error) {
	var exists bool
	err := db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM web_users)").Scan(&exists)
	return exists, err
}

func FindByEmail(ctx context.Context, db *sql.DB, email string) (Account, error) {
	return findAccount(ctx, db.QueryRowContext, "SELECT id,name,email,role,password_hash,COALESCE(identity_id,''),COALESCE(opaque_record,''::bytea),COALESCE(encrypted_identity,''::bytea) FROM web_users WHERE email=$1", email)
}

func FindByID(ctx context.Context, db *sql.DB, id string) (Account, error) {
	return findAccount(ctx, db.QueryRowContext, "SELECT id,name,email,role,password_hash,COALESCE(identity_id,''),COALESCE(opaque_record,''::bytea),COALESCE(encrypted_identity,''::bytea) FROM web_users WHERE id=$1", id)
}

func FindSession(ctx context.Context, db *sql.DB, tokenHash []byte, now time.Time) (SessionRecord, error) {
	var s SessionRecord
	err := db.QueryRowContext(ctx, `SELECT u.id,u.name,u.email,u.role,u.password_hash,COALESCE(u.identity_id,''),
	  COALESCE(u.opaque_record,''::bytea),COALESCE(u.encrypted_identity,''::bytea),s.csrf_token,s.expires_at
  FROM web_sessions s JOIN web_users u ON u.id=s.user_id
	  WHERE s.token_hash=$1 AND s.expires_at > $2`, tokenHash, now).
		Scan(&s.ID, &s.Name, &s.Email, &s.Role, &s.PasswordHash, &s.IdentityID, &s.OpaqueRecord, &s.EncryptedIdentity, &s.CSRF, &s.ExpiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return SessionRecord{}, web.ErrUnauthorized
	}
	return s, err
}

type scanner interface {
	Scan(...any) error
}

func findAccount(ctx context.Context, query func(context.Context, string, ...any) *sql.Row, statement string, args ...any) (Account, error) {
	var a Account
	err := query(ctx, statement, args...).Scan(&a.ID, &a.Name, &a.Email, &a.Role, &a.PasswordHash, &a.IdentityID, &a.OpaqueRecord, &a.EncryptedIdentity)
	if errors.Is(err, sql.ErrNoRows) {
		return Account{}, web.ErrNotFound
	}
	return a, err
}

// LockSetup serializes the first super-admin bootstrap.
func (s Store) LockSetup(ctx context.Context) error {
	_, err := s.tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended('sealr-web-setup',0))")
	return err
}

func (s Store) Count(ctx context.Context) (int, error) {
	var n int
	err := s.tx.QueryRowContext(ctx, "SELECT count(*) FROM web_users").Scan(&n)
	return n, err
}

func (s Store) FindByEmail(ctx context.Context, email string) (Account, error) {
	return findAccount(ctx, s.tx.QueryRowContext, "SELECT id,name,email,role,password_hash,COALESCE(identity_id,''),COALESCE(opaque_record,''::bytea),COALESCE(encrypted_identity,''::bytea) FROM web_users WHERE email=$1", email)
}

func (s Store) FindByID(ctx context.Context, id string) (Account, error) {
	return findAccount(ctx, s.tx.QueryRowContext, "SELECT id,name,email,role,password_hash,COALESCE(identity_id,''),COALESCE(opaque_record,''::bytea),COALESCE(encrypted_identity,''::bytea) FROM web_users WHERE id=$1", id)
}

func (s Store) InsertUser(ctx context.Context, a Account) error {
	_, err := s.tx.ExecContext(ctx, `INSERT INTO web_users(id,name,email,password_hash,role,identity_id,opaque_record,encrypted_identity)
	  VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, a.ID, a.Name, a.Email, a.PasswordHash, a.Role, nullText(a.IdentityID), nullBytes(a.OpaqueRecord), nullBytes(a.EncryptedIdentity))
	if isUnique(err) {
		return web.ErrEmailExists
	}
	return err
}

func (s Store) UpdatePassword(ctx context.Context, id, hash string) error {
	result, err := s.tx.ExecContext(ctx, "UPDATE web_users SET password_hash=$2 WHERE id=$1", id, hash)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return web.ErrNotFound
	}
	return nil
}

func (s Store) UpdateCredential(ctx context.Context, id string, opaqueRecord, encryptedIdentity []byte) error {
	result, err := s.tx.ExecContext(ctx, `UPDATE web_users SET opaque_record=$2, encrypted_identity=$3 WHERE id=$1`,
		id, nullBytes(opaqueRecord), nullBytes(encryptedIdentity))
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return web.ErrNotFound
	}
	return nil
}

func (s Store) CreateSession(ctx context.Context, tokenHash []byte, userID, csrf string, expires, now time.Time) error {
	if _, err := s.tx.ExecContext(ctx, "DELETE FROM web_sessions WHERE expires_at < $1", now); err != nil {
		return err
	}
	_, err := s.tx.ExecContext(ctx, `INSERT INTO web_sessions(token_hash,user_id,csrf_token,expires_at)
  VALUES($1,$2,$3,$4)`, tokenHash, userID, csrf, expires)
	return err
}

func (s Store) DeleteSession(ctx context.Context, tokenHash []byte) error {
	_, err := s.tx.ExecContext(ctx, "DELETE FROM web_sessions WHERE token_hash=$1", tokenHash)
	return err
}

func (s Store) DeleteOtherSessions(ctx context.Context, userID string, keepTokenHash []byte) error {
	_, err := s.tx.ExecContext(ctx, "DELETE FROM web_sessions WHERE user_id=$1 AND token_hash<>$2", userID, keepTokenHash)
	return err
}

func (s Store) ListByIDs(ctx context.Context, ids []string) (map[string]Account, error) {
	out := make(map[string]Account, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.tx.QueryContext(ctx, `SELECT id,name,email,role,password_hash,COALESCE(identity_id,''),COALESCE(opaque_record,''::bytea),COALESCE(encrypted_identity,''::bytea) FROM web_users WHERE id=ANY($1)`, pq.Array(ids))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var account Account
		if err := rows.Scan(&account.ID, &account.Name, &account.Email, &account.Role, &account.PasswordHash, &account.IdentityID, &account.OpaqueRecord, &account.EncryptedIdentity); err != nil {
			return nil, err
		}
		out[account.ID] = account
	}
	return out, rows.Err()
}

func nullText(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func nullBytes(value []byte) any {
	if len(value) == 0 {
		return nil
	}
	return value
}

func isUnique(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "23505"
}
