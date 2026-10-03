package secret

import (
	"context"

	"github.com/google/uuid"

	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/domain"
	"github.com/moin84/sealr/backend/internal/history"
)

// Verify recomputes the file's hash chain from its first commit.
func (s *Service) Verify(ctx context.Context, user dbq.User, ref FileRef) (VerifyResult, error) {
	t, err := s.resolveFile(ctx, user, ref, domain.RoleViewer)
	if err != nil {
		return VerifyResult{}, err
	}
	return verifyChain(ctx, s.store.Queries, t.file)
}

// verifyChain checks that every stored hash matches its recomputed hash,
// that each commit points at the previous one, and that the file's head is
// the last commit.
func verifyChain(ctx context.Context, q *dbq.Queries, file dbq.EnvFile) (VerifyResult, error) {
	commits, err := q.ListCommitsForVerify(ctx, file.ID)
	if err != nil {
		return VerifyResult{}, err
	}
	entries, err := entriesByCommit(ctx, q, file.ID)
	if err != nil {
		return VerifyResult{}, err
	}
	prevHash := ""
	var prevID *uuid.UUID
	for i, c := range commits {
		want := history.Hash(history.Commit{
			ParentHash: prevHash, ID: c.ID, FileID: file.ID, AuthorID: c.AuthorID,
			Message: c.Message, RevertOf: c.RevertOf, CreatedAt: c.CreatedAt, Entries: entries[c.ID],
		})
		if !sameID(prevID, c.ParentID) || want != c.Hash {
			return broken(c.ID, i), nil
		}
		prevHash, prevID = c.Hash, &c.ID
	}
	if !sameID(prevID, file.HeadCommitID) {
		if prevID == nil {
			return VerifyResult{}, nil
		}
		return broken(*prevID, len(commits)), nil
	}
	return VerifyResult{Valid: true, CommitsChecked: len(commits)}, nil
}

func entriesByCommit(ctx context.Context, q *dbq.Queries, fileID uuid.UUID) (map[uuid.UUID][]history.Entry, error) {
	rows, err := q.ListEntriesForVerify(ctx, fileID)
	if err != nil {
		return nil, err
	}
	out := map[uuid.UUID][]history.Entry{}
	for _, e := range rows {
		out[e.CommitID] = append(out[e.CommitID], history.Entry{Key: e.Key, Op: e.Op, ValueSealed: e.ValueSealed})
	}
	return out, nil
}

func sameID(a, b *uuid.UUID) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}

func broken(id uuid.UUID, checked int) VerifyResult {
	return VerifyResult{Valid: false, CommitsChecked: checked, BrokenAt: &id}
}
