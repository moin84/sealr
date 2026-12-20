// Package projects exposes the projects module contract.
package projects

import (
	"context"
	application "sealr/backend/internal/modules/projects/internal/application"
	"sealr/backend/protocol/projects"
)

type Accounts = application.Accounts
type History = application.History

var ErrFull = application.ErrFull

func Execute(ctx context.Context, request projects.Request, accounts Accounts, history History) ([]projects.Event, error) {
	return application.Execute(ctx, request, accounts, history)
}
