// Package project manages projects, their members, and who may do what on
// each project.
package project

import (
	"github.com/moin84/sealr/backend/internal/audit"
	"github.com/moin84/sealr/backend/internal/crypto"
	"github.com/moin84/sealr/backend/internal/store"
)

type Service struct {
	store *store.Store
	keys  *crypto.Keyring
	audit *audit.Recorder
}

func New(st *store.Store, keys *crypto.Keyring, rec *audit.Recorder) *Service {
	return &Service{store: st, keys: keys, audit: rec}
}
