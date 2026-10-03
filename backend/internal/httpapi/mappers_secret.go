package httpapi

import (
	"github.com/moin84/sealr/backend/api"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/secret"
)

func toAuthor(a secret.Author) api.UserRef { return api.UserRef{Id: a.ID, Name: a.Name} }

func toFolder(f secret.Folder) api.Folder {
	return api.Folder{Id: f.ID, Name: f.Name, Files: mapSlice(f.Files, func(r dbq.ListFilesForProjectRow) api.EnvFile {
		return api.EnvFile{Id: r.ID, Name: r.Name, HeadCommitId: r.HeadCommitID, SecretCount: int(r.SecretCount), CreatedAt: r.CreatedAt}
	})}
}

func toSecret(s secret.Secret) api.Secret {
	return api.Secret{Key: s.Key, Value: s.Value, CommitId: s.CommitID, UpdatedAt: s.UpdatedAt, UpdatedBy: toAuthor(s.UpdatedBy)}
}

func toChangeSummary(c secret.ChangeSummary) api.ChangeSummary {
	return api.ChangeSummary{Key: c.Key, Op: api.ChangeOp(c.Op)}
}

func toCommitSummary(c secret.CommitSummary) api.CommitSummary {
	return api.CommitSummary{
		Id: c.ID, ParentId: c.ParentID, Author: toAuthor(c.Author), Message: c.Message,
		CreatedAt: c.CreatedAt, Hash: c.Hash, Changes: mapSlice(c.Changes, toChangeSummary),
	}
}

func toCommitResult(r secret.CommitResult) api.CommitResult {
	out := api.CommitResult{Changed: r.Changed}
	if r.Commit != nil {
		c := toCommitSummary(*r.Commit)
		out.Commit = &c
	}
	return out
}

func toCommitDetail(d secret.CommitDetail) api.CommitDetail {
	return api.CommitDetail{
		Id: d.ID, ParentId: d.ParentID, Author: toAuthor(d.Author), Message: d.Message,
		CreatedAt: d.CreatedAt, Hash: d.Hash,
		Changes: mapSlice(d.Changes, func(c secret.ChangeDetail) api.ChangeDetail {
			return api.ChangeDetail{Key: c.Key, Op: api.ChangeOp(c.Op), OldValue: c.OldValue, NewValue: c.NewValue}
		}),
	}
}

func toKeyHistoryEntry(e secret.KeyHistoryEntry) api.KeyHistoryEntry {
	return api.KeyHistoryEntry{
		CommitId: e.CommitID, Author: toAuthor(e.Author), Message: e.Message,
		CreatedAt: e.CreatedAt, Op: api.ChangeOp(e.Op), Value: e.Value,
	}
}
