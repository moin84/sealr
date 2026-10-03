package secret

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/moin84/sealr/backend/internal/apperr"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/domain"
	"github.com/moin84/sealr/backend/internal/store"
)

// Revert undoes one commit by writing a new commit that restores each key
// it touched to its earlier value. History is never rewritten. If a later
// commit changed one of those keys, the revert is refused rather than
// silently overwriting newer work.
func (s *Service) Revert(ctx context.Context, user dbq.User, ref FileRef, commitID uuid.UUID) (CommitResult, error) {
	t, err := s.resolveFile(ctx, user, ref, domain.RoleEditor)
	if err != nil {
		return CommitResult{}, err
	}
	reverted, err := s.store.GetCommit(ctx, dbq.GetCommitParams{ID: commitID, EnvFileID: t.file.ID})
	if store.IsNoRows(err) {
		return CommitResult{}, apperr.NotFound("commit not found")
	}
	if err != nil {
		return CommitResult{}, err
	}
	return s.commit(ctx, commitRequest{
		user: user, t: t, message: fmt.Sprintf("Revert %q", reverted.Message), revertOf: &reverted.ID,
		plan: func(q *dbq.Queries, c *fileCipher, cur state) ([]Change, error) {
			return planRevert(ctx, q, c, reverted, cur)
		},
	})
}

func planRevert(ctx context.Context, q *dbq.Queries, c *fileCipher, reverted dbq.GetCommitRow, cur state) ([]Change, error) {
	entries, err := q.ListCommitEntries(ctx, reverted.ID)
	if err != nil {
		return nil, err
	}
	changes := make([]Change, 0, len(entries))
	for _, e := range entries {
		existing, exists := cur[e.Key]
		changedLater := (domain.ChangeOp(e.Op) == domain.OpSet && (!exists || existing.commitID != reverted.ID)) ||
			(domain.ChangeOp(e.Op) == domain.OpDelete && exists)
		if changedLater {
			return nil, apperr.Conflict("%q was changed by a later commit; revert that commit first", e.Key)
		}
		ch, err := previousValue(ctx, q, c, e.Key, reverted.Seq)
		if err != nil {
			return nil, err
		}
		changes = append(changes, ch)
	}
	return changes, nil
}

// previousValue is the change that restores key to its state before seq.
func previousValue(ctx context.Context, q *dbq.Queries, c *fileCipher, key string, seq int64) (Change, error) {
	prev, err := q.GetPreviousEntry(ctx, dbq.GetPreviousEntryParams{EnvFileID: c.t.file.ID, Key: key, Seq: seq})
	if store.IsNoRows(err) || (err == nil && domain.ChangeOp(prev.Op) == domain.OpDelete) {
		return Change{Key: key, Op: domain.OpDelete}, nil
	}
	if err != nil {
		return Change{}, err
	}
	v, err := c.open(prev.CommitID, key, prev.ValueSealed)
	return Change{Key: key, Op: domain.OpSet, Value: v}, err
}
