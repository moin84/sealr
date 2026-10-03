package identity

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/moin84/sealr/backend/internal/auth"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/domain"
	"github.com/moin84/sealr/backend/internal/reqctx"
	"github.com/moin84/sealr/backend/internal/store"
)

const (
	tokenPrefix = "sealr_"
	tokenBytes  = 32
	maxUAChars  = 256
	touchEvery  = time.Minute
)

// Session is an authenticated caller.
type Session struct {
	ID   uuid.UUID
	User dbq.User
}

// NewSession is a freshly issued token. Only its SHA-256 hash is stored.
type NewSession struct {
	Token string
	TTL   time.Duration
	Kind  domain.ClientKind
}

func (s *Service) TTL(kind domain.ClientKind) time.Duration {
	if kind == domain.ClientCLI {
		return s.settings.CLISessionTTL
	}
	return s.settings.WebSessionTTL
}

// StartSession issues a session token for user.
func (s *Service) StartSession(ctx context.Context, user dbq.User, kind domain.ClientKind) (NewSession, error) {
	if kind != domain.ClientCLI {
		kind = domain.ClientWeb
	}
	token, hash, err := auth.NewToken(tokenPrefix, tokenBytes)
	if err != nil {
		return NewSession{}, err
	}
	meta := reqctx.From(ctx)
	ua := meta.UserAgent
	if len(ua) > maxUAChars {
		ua = ua[:maxUAChars]
	}
	ttl := s.TTL(kind)
	err = s.store.CreateSession(ctx, dbq.CreateSessionParams{
		ID: uuid.New(), UserID: user.ID, TokenHash: hash, Kind: string(kind),
		Ip: &meta.IP, UserAgent: &ua, ExpiresAt: time.Now().Add(ttl),
	})
	if err != nil {
		return NewSession{}, err
	}
	s.audit.RecordBy(ctx, user, "login", string(kind))
	return NewSession{Token: token, TTL: ttl, Kind: kind}, nil
}

// Authenticate resolves a token to a session, sliding its expiry. It returns
// (nil, nil) for unknown or expired tokens.
func (s *Service) Authenticate(ctx context.Context, token string) (*Session, error) {
	row, err := s.store.GetSessionByTokenHash(ctx, auth.HashToken(token))
	if store.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if time.Since(row.Session.LastUsedAt) > touchEvery {
		expires := time.Now().Add(s.TTL(domain.ClientKind(row.Session.Kind)))
		if err := s.store.TouchSession(ctx, dbq.TouchSessionParams{ID: row.Session.ID, ExpiresAt: expires}); err != nil {
			return nil, err
		}
	}
	return &Session{ID: row.Session.ID, User: row.User}, nil
}

// Logout revokes one session.
func (s *Service) Logout(ctx context.Context, sess *Session) error {
	if err := s.store.DeleteSession(ctx, sess.ID); err != nil {
		return err
	}
	s.audit.RecordBy(ctx, sess.User, "logout", "")
	return nil
}

// DeleteExpiredSessions removes sessions past their expiry.
func (s *Service) DeleteExpiredSessions(ctx context.Context) (int64, error) {
	return s.store.DeleteExpiredSessions(ctx)
}
