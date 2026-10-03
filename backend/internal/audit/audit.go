// Package audit records security-relevant events and lists them for the
// super admin.
package audit

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/moin84/sealr/backend/internal/apperr"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/reqctx"
)

type Recorder struct {
	q   *dbq.Queries
	log *slog.Logger
}

func New(q *dbq.Queries, log *slog.Logger) *Recorder { return &Recorder{q: q, log: log} }

// Record writes an event. Failures are logged, never returned: auditing must
// not break the operation being audited.
func (r *Recorder) Record(ctx context.Context, actor *uuid.UUID, action, target string) {
	ip := reqctx.From(ctx).IP
	err := r.q.InsertAudit(ctx, dbq.InsertAuditParams{ActorID: actor, Action: action, Target: target, Ip: &ip})
	if err != nil {
		r.log.Error("writing audit log", "action", action, "err", err)
	}
}

// RecordBy is Record for a known user.
func (r *Recorder) RecordBy(ctx context.Context, user dbq.User, action, target string) {
	r.Record(ctx, &user.ID, action, target)
}

// Prune deletes entries older than retention and returns how many were removed.
func (r *Recorder) Prune(ctx context.Context, retention time.Duration) (int64, error) {
	return r.q.DeleteAuditBefore(ctx, time.Now().Add(-retention))
}

// List returns the newest entries. Super admin only.
func (r *Recorder) List(ctx context.Context, user dbq.User, limit int32) ([]dbq.ListAuditRow, error) {
	if !user.IsSuperAdmin {
		return nil, apperr.ErrForbidden
	}
	return r.q.ListAudit(ctx, limit)
}
