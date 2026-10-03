package secret

import (
	"context"
	"sort"

	"github.com/google/uuid"

	"github.com/moin84/sealr/backend/internal/apperr"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/domain"
)

type currentValue struct {
	value    string
	commitID uuid.UUID
}

// state is the decrypted head of a file, by key.
type state map[string]currentValue

// planner decides the changes to make given the file's current state. It
// runs inside the commit transaction, after the file row is locked.
type planner func(q *dbq.Queries, c *fileCipher, cur state) ([]Change, error)

type commitRequest struct {
	user     dbq.User
	t        target
	base     *uuid.UUID
	message  string
	revertOf *uuid.UUID
	plan     planner
}

var errStaleBase = apperr.Conflict("this file was changed by someone else since you loaded it; reload and try again")

// commit runs a planner against the file's current state under a row lock,
// drops no-op changes and appends one commit. No commit is written when
// nothing would change.
func (s *Service) commit(ctx context.Context, req commitRequest) (CommitResult, error) {
	c, err := s.cipherFor(req.t)
	if err != nil {
		return CommitResult{}, err
	}
	defer c.Close()

	var result CommitResult
	err = s.store.InTx(ctx, func(q *dbq.Queries) error {
		head, err := q.LockFileHead(ctx, req.t.file.ID)
		if err != nil {
			return err
		}
		if req.base != nil && (head == nil || *head != *req.base) {
			return errStaleBase
		}
		cur, err := loadState(ctx, q, c)
		if err != nil {
			return err
		}
		planned, err := req.plan(q, c, cur)
		if err != nil {
			return err
		}
		changes := dropNoops(planned, cur)
		if len(changes) == 0 {
			return nil
		}
		summary, err := appendCommit(ctx, q, c, req, head, cur, changes)
		result = CommitResult{Changed: true, Commit: summary}
		return err
	})
	if err == nil && result.Changed {
		s.audit.RecordBy(ctx, req.user, "secrets.write", req.t.String()+"@"+result.Commit.ID.String())
	}
	return result, err
}

func loadState(ctx context.Context, q *dbq.Queries, c *fileCipher) (state, error) {
	rows, err := q.ListCurrentSecrets(ctx, c.t.file.ID)
	if err != nil {
		return nil, err
	}
	cur := make(state, len(rows))
	for _, r := range rows {
		v, err := c.open(r.CommitID, r.Key, r.ValueSealed)
		if err != nil {
			return nil, err
		}
		cur[r.Key] = currentValue{value: v, commitID: r.CommitID}
	}
	return cur, nil
}

// dropNoops removes sets to the same value and deletes of absent keys, and
// sorts the rest by key.
func dropNoops(planned []Change, cur state) []Change {
	var out []Change
	for _, ch := range planned {
		existing, exists := cur[ch.Key]
		sameValue := ch.Op == domain.OpSet && exists && existing.value == ch.Value
		absent := ch.Op == domain.OpDelete && !exists
		if !sameValue && !absent {
			out = append(out, ch)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}
