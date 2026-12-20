// Package projects coordinates authorized reads and writes of a signed project.
package projects

import (
	"context"
	"errors"

	domain "sealr/backend/protocol/projects"
)

var ErrFull = errors.New("project history limit reached")

type Accounts interface {
	RequireEnabled(context.Context, string) error
}

type History interface {
	Load(context.Context, string) ([]domain.Event, error)
	Append(context.Context, int, domain.Event) error
}

// Execute requires an authenticated request. Both dependencies share the project transaction.
func Execute(ctx context.Context, r domain.Request, accounts Accounts, history History) ([]domain.Event, error) {
	// A principal may have been disabled since the nonce was committed.
	if err := accounts.RequireEnabled(ctx, r.Actor); err != nil {
		return nil, err
	}
	events, err := history.Load(ctx, r.Project)
	if err != nil {
		return nil, err
	}
	state, err := domain.Replay(r.Project, events, "")
	if err != nil {
		return nil, err
	}
	if state.Members[r.Actor] == "" && (len(events) > 0 || r.Append == nil) {
		return nil, domain.ErrDenied
	}
	if r.Append == nil {
		return events, nil
	}
	next := *r.Append
	if next.Author != r.Actor {
		return nil, domain.ErrDenied
	}
	if err = state.Apply(next); err != nil {
		return nil, err
	}
	if next.Role != "" && next.Role != domain.Remove && next.Target != r.Actor {
		if err = accounts.RequireEnabled(ctx, next.Target); err != nil {
			return nil, err
		}
	}
	events = append(events, next)
	if len(events) > domain.MaxEvents || len(domain.Encode(events)) > domain.MaxHistory {
		return nil, ErrFull
	}
	if err = history.Append(ctx, len(events), next); err != nil {
		return nil, err
	}
	return events, nil
}
