package secret

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/domain"
	"github.com/moin84/sealr/backend/internal/history"
)

// appendCommit seals the changes, links the commit into the file's hash
// chain, and updates the materialized head.
func appendCommit(ctx context.Context, q *dbq.Queries, c *fileCipher, req commitRequest, head *uuid.UUID, cur state, changes []Change) (*CommitSummary, error) {
	parentHash, err := parentHashOf(ctx, q, c.t.file.ID, head)
	if err != nil {
		return nil, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	createdAt := history.Timestamp(time.Now())
	message := strings.TrimSpace(req.message)
	if message == "" {
		message = defaultMessage(changes, cur)
	}
	entries, err := sealEntries(c, id, changes)
	if err != nil {
		return nil, err
	}
	hash := history.Hash(history.Commit{
		ParentHash: parentHash, ID: id, FileID: c.t.file.ID, AuthorID: req.user.ID,
		Message: message, RevertOf: req.revertOf, CreatedAt: createdAt, Entries: entries,
	})
	if _, err := q.InsertCommit(ctx, dbq.InsertCommitParams{
		ID: id, EnvFileID: c.t.file.ID, ParentID: head, AuthorID: req.user.ID,
		Message: message, RevertOf: req.revertOf, CreatedAt: createdAt, Hash: hash,
	}); err != nil {
		return nil, err
	}
	if err := writeEntries(ctx, q, c.t.file.ID, id, entries); err != nil {
		return nil, err
	}
	if err := q.SetFileHead(ctx, dbq.SetFileHeadParams{ID: c.t.file.ID, HeadCommitID: &id}); err != nil {
		return nil, err
	}
	return &CommitSummary{
		CommitMeta: CommitMeta{ID: id, ParentID: head, Author: Author{ID: req.user.ID, Name: req.user.Name}, Message: message, CreatedAt: createdAt, Hash: hash},
		Changes:    summarize(entries),
	}, nil
}

func parentHashOf(ctx context.Context, q *dbq.Queries, fileID uuid.UUID, head *uuid.UUID) (string, error) {
	if head == nil {
		return "", nil
	}
	parent, err := q.GetCommit(ctx, dbq.GetCommitParams{ID: *head, EnvFileID: fileID})
	return parent.Hash, err
}

func sealEntries(c *fileCipher, commitID uuid.UUID, changes []Change) ([]history.Entry, error) {
	entries := make([]history.Entry, len(changes))
	for i, ch := range changes {
		entries[i] = history.Entry{Key: ch.Key, Op: string(ch.Op)}
		if ch.Op == domain.OpSet {
			sealed, err := c.seal(commitID, ch.Key, ch.Value)
			if err != nil {
				return nil, err
			}
			entries[i].ValueSealed = sealed
		}
	}
	return entries, nil
}

func writeEntries(ctx context.Context, q *dbq.Queries, fileID, commitID uuid.UUID, entries []history.Entry) error {
	for _, e := range entries {
		if err := q.InsertCommitEntry(ctx, dbq.InsertCommitEntryParams{CommitID: commitID, Key: e.Key, Op: e.Op, ValueSealed: e.ValueSealed}); err != nil {
			return err
		}
		var err error
		if domain.ChangeOp(e.Op) == domain.OpSet {
			err = q.UpsertCurrentSecret(ctx, dbq.UpsertCurrentSecretParams{EnvFileID: fileID, Key: e.Key, CommitID: commitID})
		} else {
			err = q.DeleteCurrentSecret(ctx, dbq.DeleteCurrentSecretParams{EnvFileID: fileID, Key: e.Key})
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func summarize(entries []history.Entry) []ChangeSummary {
	out := make([]ChangeSummary, len(entries))
	for i, e := range entries {
		out[i] = ChangeSummary{Key: e.Key, Op: domain.ChangeOp(e.Op)}
	}
	return out
}
