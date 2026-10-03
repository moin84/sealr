package secret

import (
	"context"

	"github.com/google/uuid"

	"github.com/moin84/sealr/backend/internal/apperr"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/domain"
	"github.com/moin84/sealr/backend/internal/store"
)

// ListCommits returns the file's log, newest first, without values.
func (s *Service) ListCommits(ctx context.Context, user dbq.User, ref FileRef, limit int32) ([]CommitSummary, error) {
	t, err := s.resolveFile(ctx, user, ref, domain.RoleViewer)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.ListCommits(ctx, dbq.ListCommitsParams{EnvFileID: t.file.ID, Limit: limit})
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	ops, err := s.store.ListEntryOpsForCommits(ctx, ids)
	if err != nil {
		return nil, err
	}
	changes := map[uuid.UUID][]ChangeSummary{}
	for _, o := range ops {
		changes[o.CommitID] = append(changes[o.CommitID], ChangeSummary{Key: o.Key, Op: domain.ChangeOp(o.Op)})
	}
	out := make([]CommitSummary, len(rows))
	for i, r := range rows {
		out[i] = CommitSummary{
			CommitMeta: CommitMeta{ID: r.ID, ParentID: r.ParentID, Author: Author{ID: r.AuthorID, Name: r.AuthorName}, Message: r.Message, CreatedAt: r.CreatedAt, Hash: r.Hash},
			Changes:    changes[r.ID],
		}
	}
	return out, nil
}

// GetCommit returns one commit with each key's value before and after it.
func (s *Service) GetCommit(ctx context.Context, user dbq.User, ref FileRef, commitID uuid.UUID) (CommitDetail, error) {
	t, err := s.resolveFile(ctx, user, ref, domain.RoleViewer)
	if err != nil {
		return CommitDetail{}, err
	}
	row, err := s.store.GetCommit(ctx, dbq.GetCommitParams{ID: commitID, EnvFileID: t.file.ID})
	if store.IsNoRows(err) {
		return CommitDetail{}, apperr.NotFound("commit not found")
	}
	if err != nil {
		return CommitDetail{}, err
	}
	entries, err := s.store.ListCommitEntries(ctx, row.ID)
	if err != nil {
		return CommitDetail{}, err
	}
	c, err := s.cipherFor(t)
	if err != nil {
		return CommitDetail{}, err
	}
	defer c.Close()

	out := CommitDetail{
		CommitMeta: CommitMeta{ID: row.ID, ParentID: row.ParentID, Author: Author{ID: row.AuthorID, Name: row.AuthorName}, Message: row.Message, CreatedAt: row.CreatedAt, Hash: row.Hash},
		Changes:    make([]ChangeDetail, len(entries)),
	}
	for i, e := range entries {
		if out.Changes[i], err = s.changeDetail(ctx, c, row, e); err != nil {
			return CommitDetail{}, err
		}
	}
	s.audit.RecordBy(ctx, user, "history.read", t.String()+"@"+row.ID.String())
	return out, nil
}

func (s *Service) changeDetail(ctx context.Context, c *fileCipher, row dbq.GetCommitRow, e dbq.ListCommitEntriesRow) (ChangeDetail, error) {
	d := ChangeDetail{Key: e.Key, Op: domain.ChangeOp(e.Op)}
	var err error
	if d.Op == domain.OpSet {
		if d.NewValue, err = c.openPtr(row.ID, e.Key, e.ValueSealed); err != nil {
			return d, err
		}
	}
	prev, err := s.store.GetPreviousEntry(ctx, dbq.GetPreviousEntryParams{EnvFileID: c.t.file.ID, Key: e.Key, Seq: row.Seq})
	if store.IsNoRows(err) {
		return d, nil
	}
	if err != nil {
		return d, err
	}
	if domain.ChangeOp(prev.Op) == domain.OpSet {
		d.OldValue, err = c.openPtr(prev.CommitID, e.Key, prev.ValueSealed)
	}
	return d, err
}
