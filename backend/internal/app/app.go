// Package app is the composition root: it wires configuration, storage,
// services and the HTTP transport together.
package app

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/moin84/sealr/backend/internal/audit"
	"github.com/moin84/sealr/backend/internal/auth"
	"github.com/moin84/sealr/backend/internal/config"
	"github.com/moin84/sealr/backend/internal/crypto"
	"github.com/moin84/sealr/backend/internal/httpapi"
	"github.com/moin84/sealr/backend/internal/identity"
	"github.com/moin84/sealr/backend/internal/invitation"
	"github.com/moin84/sealr/backend/internal/project"
	"github.com/moin84/sealr/backend/internal/secret"
	"github.com/moin84/sealr/backend/internal/store"
	"github.com/moin84/sealr/backend/internal/web"
)

type App struct {
	Handler        http.Handler
	identity       *identity.Service
	audit          *audit.Recorder
	auditRetention time.Duration
	log            *slog.Logger
}

func New(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool, keys *crypto.Keyring, log *slog.Logger) (*App, error) {
	hasher, err := auth.NewHasher(cfg.Argon2Params())
	if err != nil {
		return nil, err
	}
	st := store.New(pool)
	rec := audit.New(st.Queries, log)
	ident, err := identity.New(ctx, st, rec, hasher, identity.Settings{
		SuperAdminCode:  cfg.SuperAdminCode,
		WebSessionTTL:   cfg.WebSessionTTL,
		CLISessionTTL:   cfg.CLISessionTTL,
		MaxFailedLogins: cfg.MaxFailedLogins,
		LockoutDuration: cfg.LockoutDuration,
	})
	if err != nil {
		return nil, err
	}
	projects := project.New(st, keys, rec)
	srv := httpapi.NewServer(httpapi.Services{
		Identity:    ident,
		Projects:    projects,
		Invitations: invitation.New(st, projects, rec, hasher, cfg.InviteTTL),
		Secrets:     secret.New(st, keys, projects, rec),
		Audit:       rec,
	}, httpapi.Options{
		CookieSecure:   cfg.CookieSecure,
		TrustProxy:     cfg.TrustProxy,
		TrustedOrigins: cfg.TrustedOrigins,
		RateLimit:      cfg.RateLimit,
		AuthRateLimit:  cfg.AuthRateLimit,
		MaxBodyBytes:   cfg.MaxBodyBytes,
	}, log)
	handler, err := srv.Handler(web.Handler())
	if err != nil {
		return nil, err
	}
	return &App{Handler: handler, identity: ident, audit: rec, auditRetention: cfg.AuditRetention, log: log}, nil
}
