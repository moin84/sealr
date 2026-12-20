// Package accounts exposes the accounts module contract.
package accounts

import (
	"context"
	"database/sql"
	"sealr/backend/internal/modules/accounts/internal/domain"
	infrastructure "sealr/backend/internal/modules/accounts/internal/infrastructure"
	"sealr/backend/internal/platform/database"
	"time"
)

type Account = infrastructure.Account
type SessionRecord = infrastructure.SessionRecord

const SessionTTL = infrastructure.SessionTTL

type Store interface {
	IsSuperAdminIdentity(context.Context, string) (bool, error)
	LockSetup(context.Context) error
	Count(context.Context) (int, error)
	FindByEmail(context.Context, string) (Account, error)
	FindByID(context.Context, string) (Account, error)
	InsertUser(context.Context, Account) error
	UpdateCredential(context.Context, string, []byte, []byte) error
	DeleteOtherSessions(context.Context, string, []byte) error
	CreateSession(context.Context, []byte, string, string, time.Time, time.Time) error
	DeleteSession(context.Context, []byte) error
	ListByIDs(context.Context, []string) (map[string]Account, error)
}

func In(tx *sql.Tx) Store { return infrastructure.In(tx) }

func HasUsers(ctx context.Context, db *sql.DB) (bool, error) {
	return infrastructure.HasUsers(ctx, db)
}

func FindByEmail(ctx context.Context, db *sql.DB, email string) (Account, error) {
	return infrastructure.FindByEmail(ctx, db, email)
}

func FindByID(ctx context.Context, db *sql.DB, id string) (Account, error) {
	return infrastructure.FindByID(ctx, db, id)
}

func FindSession(ctx context.Context, db *sql.DB, tokenHash []byte, now time.Time) (SessionRecord, error) {
	return infrastructure.FindSession(ctx, db, tokenHash, now)
}

func NormalizeName(name string) (string, error)    { return domain.NormalizeName(name) }
func NormalizeEmail(email string) (string, error)  { return domain.NormalizeEmail(email) }
func HashPassword(password string) (string, error) { return infrastructure.HashPassword(password) }
func NewID() (string, error)                       { return infrastructure.NewID() }
func NewCSRF() (string, error)                     { return infrastructure.NewCSRF() }
func NewSessionToken() (string, []byte, error)     { return infrastructure.NewSessionToken() }
func HashToken(raw string) []byte                  { return infrastructure.HashToken(raw) }

func Migrations() []database.Migration { return infrastructure.Migrations() }

func Ready(ctx context.Context, db *sql.DB) error { return infrastructure.Ready(ctx, db) }
