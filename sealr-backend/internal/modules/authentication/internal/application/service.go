// Package authentication verifies signed requests and prevents nonce reuse.
package authentication

import (
	"context"
	"errors"

	"sealr/backend/protocol/projects"
)

var ErrUnverified = errors.New("unverified request")

type Accounts interface {
	RequireEnabled(context.Context, string) error
}

type Nonces interface {
	Claim(ctx context.Context, nonce string, expires, now int64) error
}

type Proof struct {
	actor, nonce string
	expires, now int64
}

// Verify rejects unsigned traffic before acquiring a database connection.
func Verify(r projects.Request, now int64) (Proof, error) {
	if !r.Valid(now) {
		return Proof{}, ErrUnverified
	}
	return Proof{actor: r.Actor, nonce: r.Nonce, expires: r.Time + projects.RequestWindow, now: now}, nil
}

// Consume runs before the project transaction so failed operations still consume their nonce.
func (p Proof) Consume(ctx context.Context, accounts Accounts, nonces Nonces) error {
	if p.actor == "" {
		return ErrUnverified
	}
	if err := accounts.RequireEnabled(ctx, p.actor); err != nil {
		return err
	}
	return nonces.Claim(ctx, p.nonce, p.expires, p.now)
}
