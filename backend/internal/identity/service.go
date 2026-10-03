// Package identity handles the one-time instance setup, login, sessions and
// user lookups.
package identity

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/moin84/sealr/backend/internal/audit"
	"github.com/moin84/sealr/backend/internal/auth"
	"github.com/moin84/sealr/backend/internal/store"
)

type Settings struct {
	SuperAdminCode string
	WebSessionTTL  time.Duration
	CLISessionTTL  time.Duration
	// An account locks for LockoutDuration after MaxFailedLogins
	// consecutive failures.
	MaxFailedLogins int32
	LockoutDuration time.Duration
}

type Service struct {
	store       *store.Store
	audit       *audit.Recorder
	hasher      *auth.Hasher
	settings    Settings
	initialized atomic.Bool
}

func New(ctx context.Context, st *store.Store, rec *audit.Recorder, hasher *auth.Hasher, settings Settings) (*Service, error) {
	s := &Service{store: st, audit: rec, hasher: hasher, settings: settings}
	done, err := st.IsInitialized(ctx)
	if err != nil {
		return nil, err
	}
	s.initialized.Store(done)
	return s, nil
}

// Initialized reports whether the super admin has signed up. Until then
// every route except setup is closed.
func (s *Service) Initialized() bool { return s.initialized.Load() }
