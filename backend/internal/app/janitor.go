package app

import (
	"context"
	"time"
)

const janitorInterval = time.Hour

// RunJanitor periodically deletes expired sessions and, when a retention is
// configured, old audit entries, until ctx is done. Commit history is never
// pruned: its hash chain must stay complete to verify.
func (a *App) RunJanitor(ctx context.Context) {
	t := time.NewTicker(janitorInterval)
	defer t.Stop()
	for {
		a.cleanup(ctx, "expired sessions", a.identity.DeleteExpiredSessions)
		if a.auditRetention > 0 {
			a.cleanup(ctx, "old audit entries", func(ctx context.Context) (int64, error) {
				return a.audit.Prune(ctx, a.auditRetention)
			})
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func (a *App) cleanup(ctx context.Context, what string, del func(context.Context) (int64, error)) {
	n, err := del(ctx)
	switch {
	case err != nil && ctx.Err() == nil:
		a.log.Error("deleting "+what, "err", err)
	case n > 0:
		a.log.Info("deleted "+what, "count", n)
	}
}
