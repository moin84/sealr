// Package authentication exposes the authentication module contract.
package authentication

import (
	"context"
	"database/sql"
	application "sealr/backend/internal/modules/authentication/internal/application"
	infrastructure "sealr/backend/internal/modules/authentication/internal/infrastructure"
	"sealr/backend/internal/platform/database"
	"sealr/backend/protocol/projects"
)

type Accounts = application.Accounts
type Nonces = application.Nonces
type Proof = application.Proof
type OpaqueCredential = infrastructure.OpaqueCredential
type OpaqueExchange = infrastructure.OpaqueExchange

var ErrUnverified = application.ErrUnverified

func Verify(request projects.Request, now int64) (Proof, error) {
	return application.Verify(request, now)
}

func In(tx *sql.Tx) Nonces { return infrastructure.In(tx) }

func NewOpaqueExchange(setup string) (*OpaqueExchange, error) {
	return infrastructure.NewOpaqueExchange(setup)
}

func GenerateOpaqueSetup() (string, error) { return infrastructure.GenerateOpaqueSetup() }

func Migrations() []database.Migration { return infrastructure.Migrations() }

func Ready(ctx context.Context, db *sql.DB) error { return infrastructure.Ready(ctx, db) }
