// Package secret manages environment folders, env files and their secrets.
// Every change to a file is an append-only, hash-chained commit whose values
// are encrypted with the project's data key.
package secret

import (
	"context"

	"github.com/moin84/sealr/backend/internal/audit"
	"github.com/moin84/sealr/backend/internal/crypto"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/domain"
	"github.com/moin84/sealr/backend/internal/project"
	"github.com/moin84/sealr/backend/internal/store"
)

// Authorizer resolves a caller's role on a project.
type Authorizer interface {
	Authorize(ctx context.Context, user dbq.User, slug string, min domain.Role) (project.Access, error)
}

type Service struct {
	store  *store.Store
	keys   *crypto.Keyring
	access Authorizer
	audit  *audit.Recorder
}

func New(st *store.Store, keys *crypto.Keyring, access Authorizer, rec *audit.Recorder) *Service {
	return &Service{store: st, keys: keys, access: access, audit: rec}
}
