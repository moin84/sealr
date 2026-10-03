package secret

import (
	"context"

	"github.com/moin84/sealr/backend/internal/apperr"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/domain"
)

// Commit applies explicit set/delete changes. Editors and admins only.
func (s *Service) Commit(ctx context.Context, user dbq.User, ref FileRef, in CommitInput) (CommitResult, error) {
	if err := validateChanges(in.Changes); err != nil {
		return CommitResult{}, err
	}
	t, err := s.resolveFile(ctx, user, ref, domain.RoleEditor)
	if err != nil {
		return CommitResult{}, err
	}
	return s.commit(ctx, commitRequest{
		user: user, t: t, base: in.Base, message: in.Message,
		plan: func(_ *dbq.Queries, _ *fileCipher, cur state) ([]Change, error) {
			for _, ch := range in.Changes {
				if _, ok := cur[ch.Key]; ch.Op == domain.OpDelete && !ok {
					return nil, apperr.Invalid("key %q does not exist", ch.Key)
				}
			}
			return in.Changes, nil
		},
	})
}

// Replace makes the file match exactly: missing keys are deleted.
func (s *Service) Replace(ctx context.Context, user dbq.User, ref FileRef, in ReplaceInput) (CommitResult, error) {
	desired, err := toMap(in.Secrets)
	if err != nil {
		return CommitResult{}, err
	}
	t, err := s.resolveFile(ctx, user, ref, domain.RoleEditor)
	if err != nil {
		return CommitResult{}, err
	}
	return s.commit(ctx, commitRequest{
		user: user, t: t, base: in.Base, message: in.Message,
		plan: func(_ *dbq.Queries, _ *fileCipher, cur state) ([]Change, error) {
			var changes []Change
			for k := range cur {
				if _, keep := desired[k]; !keep {
					changes = append(changes, Change{Key: k, Op: domain.OpDelete})
				}
			}
			for k, v := range desired {
				changes = append(changes, Change{Key: k, Op: domain.OpSet, Value: v})
			}
			return changes, nil
		},
	})
}

func validateChanges(changes []Change) error {
	if len(changes) == 0 {
		return apperr.Invalid("no changes given")
	}
	seen := map[string]bool{}
	for _, ch := range changes {
		if seen[ch.Key] {
			return apperr.Invalid("key %q appears more than once", ch.Key)
		}
		seen[ch.Key] = true
		if ch.Op != domain.OpSet && ch.Op != domain.OpDelete {
			return apperr.Invalid("key %q: unknown operation %q", ch.Key, ch.Op)
		}
	}
	return nil
}

func toMap(kvs []KeyValue) (map[string]string, error) {
	out := make(map[string]string, len(kvs))
	for _, kv := range kvs {
		if _, dup := out[kv.Key]; dup {
			return nil, apperr.Invalid("key %q appears more than once", kv.Key)
		}
		out[kv.Key] = kv.Value
	}
	return out, nil
}
