// Package app assembles the backend modules and sets transaction boundaries.
package app

import (
	"context"
	"database/sql"
	"time"

	"sealr/backend/internal/modules/accounts/api"
	"sealr/backend/internal/modules/audit/api"
	"sealr/backend/internal/modules/authentication/api"
	"sealr/backend/internal/modules/identity/api"
	"sealr/backend/internal/modules/projects/api"
	"sealr/backend/internal/modules/revisions/api"
	"sealr/backend/internal/modules/workspace/api"
	"sealr/backend/internal/platform/database"
	domain "sealr/backend/protocol/projects"
)

type application struct {
	db     *sql.DB
	opaque *authentication.OpaqueExchange
}

func (a application) Migrate(ctx context.Context) error {
	steps := identity.Migrations()
	steps = append(steps, authentication.Migrations()...)
	steps = append(steps, revisions.Migrations()...)
	steps = append(steps, audit.Migrations()...)
	steps = append(steps, accounts.Migrations()...)
	steps = append(steps, workspace.Migrations()...)
	steps = append(steps, database.TransitionMigration())
	return database.Migrate(ctx, a.db, steps...)
}

func (a application) Ready(ctx context.Context) error {
	for _, check := range []func(context.Context, *sql.DB) error{identity.Ready, authentication.Ready, revisions.Ready, audit.Ready, accounts.Ready, workspace.Ready} {
		if err := check(ctx, a.db); err != nil {
			return err
		}
	}
	return nil
}

func (a application) Execute(ctx context.Context, r domain.Request) ([]domain.Event, error) {
	proof, err := authentication.Verify(r, time.Now().Unix())
	if err != nil {
		return nil, err
	}
	if err := a.consumeProof(ctx, proof); err != nil {
		return nil, err
	}

	var events []domain.Event
	err = database.Within(ctx, a.db, func(tx *sql.Tx) error {
		blocked, err := accounts.In(tx).IsSuperAdminIdentity(ctx, r.Actor)
		if err != nil {
			return err
		}
		if blocked {
			return domain.ErrDenied
		}
		var executeErr error
		events, executeErr = projects.Execute(ctx, r, identity.In(tx), revisions.In(tx))
		return executeErr
	})
	if err != nil {
		return nil, err
	}
	return events, nil
}

func (a application) consumeProof(ctx context.Context, proof authentication.Proof) error {
	return database.Within(ctx, a.db, func(tx *sql.Tx) error {
		return proof.Consume(ctx, identity.In(tx), authentication.In(tx))
	})
}
