package secret

import (
	"context"

	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/domain"
)

// ListSecrets returns the decrypted values at the file's head. Every read is audited.
func (s *Service) ListSecrets(ctx context.Context, user dbq.User, ref FileRef) (SecretList, error) {
	t, err := s.resolveFile(ctx, user, ref, domain.RoleViewer)
	if err != nil {
		return SecretList{}, err
	}
	c, err := s.cipherFor(t)
	if err != nil {
		return SecretList{}, err
	}
	defer c.Close()
	rows, err := s.store.ListCurrentSecrets(ctx, t.file.ID)
	if err != nil {
		return SecretList{}, err
	}
	out := SecretList{Head: t.file.HeadCommitID, Secrets: make([]Secret, len(rows))}
	for i, r := range rows {
		v, err := c.open(r.CommitID, r.Key, r.ValueSealed)
		if err != nil {
			return SecretList{}, err
		}
		out.Secrets[i] = Secret{
			Key: r.Key, Value: v, CommitID: r.CommitID, UpdatedAt: r.CreatedAt,
			UpdatedBy: Author{ID: r.AuthorID, Name: r.AuthorName},
		}
	}
	s.audit.RecordBy(ctx, user, "secrets.read", t.String())
	return out, nil
}

// KeyHistory returns every change to one key, newest first (blame).
func (s *Service) KeyHistory(ctx context.Context, user dbq.User, ref FileRef, key string) ([]KeyHistoryEntry, error) {
	t, err := s.resolveFile(ctx, user, ref, domain.RoleViewer)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.ListKeyHistory(ctx, dbq.ListKeyHistoryParams{EnvFileID: t.file.ID, Key: key})
	if err != nil {
		return nil, err
	}
	c, err := s.cipherFor(t)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	out := make([]KeyHistoryEntry, len(rows))
	for i, r := range rows {
		e := KeyHistoryEntry{
			CommitID: r.CommitID, Author: Author{ID: r.AuthorID, Name: r.AuthorName},
			Message: r.Message, CreatedAt: r.CreatedAt, Op: domain.ChangeOp(r.Op),
		}
		if e.Op == domain.OpSet {
			if e.Value, err = c.openPtr(r.CommitID, key, r.ValueSealed); err != nil {
				return nil, err
			}
		}
		out[i] = e
	}
	s.audit.RecordBy(ctx, user, "history.read", t.String()+"#"+key)
	return out, nil
}
