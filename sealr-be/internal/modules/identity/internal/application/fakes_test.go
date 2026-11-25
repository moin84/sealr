package application

import (
	"bytes"
	"context"
	"testing"
	"time"

	"sealr/internal/modules/audit"
	"sealr/internal/modules/identity/internal/domain"
	"sealr/internal/modules/keyring"
)

type fakeUsers struct{ admin *domain.User }

func (f *fakeUsers) FindSuperAdmin(context.Context) (*domain.User, error) {
	if f.admin == nil {
		return nil, domain.ErrSuperAdminNotFound
	}
	u := *f.admin
	return &u, nil
}
func (f *fakeUsers) LockSuperAdmin(ctx context.Context) (*domain.User, error) {
	return f.FindSuperAdmin(ctx)
}
func (f *fakeUsers) Create(_ context.Context, u *domain.User) error {
	if f.admin != nil {
		return domain.ErrSuperAdminExists
	}
	u.ID, u.CreatedAt, u.UpdatedAt = "u-1", time.Now(), time.Now()
	c := *u
	f.admin = &c
	return nil
}
func (f *fakeUsers) Update(_ context.Context, u *domain.User) error {
	c := *u
	f.admin = &c
	return nil
}

// fakeHasher "hashes" by prefixing, which keeps tests fast and deterministic.
type fakeHasher struct{}

func (fakeHasher) Hash(pw []byte) (string, error) { return "h:" + string(pw), nil }
func (fakeHasher) Verify(pw []byte, h string) (bool, error) {
	return h == "h:"+string(pw), nil
}

type fakeKeyring struct{ key keyring.MasterKey }

func (f *fakeKeyring) EnsureInitialized(_ context.Context, mk keyring.MasterKey) (bool, error) {
	if f.key == nil {
		f.key = bytes.Clone(mk)
		return true, nil
	}
	return false, f.Verify(context.Background(), mk)
}
func (f *fakeKeyring) Verify(_ context.Context, mk keyring.MasterKey) error {
	if f.key == nil {
		return keyring.ErrNotInitialized
	}
	if !bytes.Equal(f.key, mk) {
		return keyring.ErrWrongMasterKey
	}
	return nil
}

type fakeAudit struct{ events []audit.Event }

func (f *fakeAudit) Record(_ context.Context, e audit.Event) error {
	f.events = append(f.events, e)
	return nil
}

type passthroughTx struct{}

func (passthroughTx) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type fixture struct {
	svc   *SuperAdminService
	users *fakeUsers
	kr    *fakeKeyring
	audit *fakeAudit
	mk    keyring.MasterKey
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{users: &fakeUsers{}, kr: &fakeKeyring{}, audit: &fakeAudit{}, mk: bytes.Repeat([]byte{7}, 32)}
	f.svc = NewSuperAdminService(f.users, fakeHasher{}, f.kr, f.audit, passthroughTx{})
	return f
}

func (f *fixture) create(t *testing.T) {
	t.Helper()
	if _, err := f.svc.Create(context.Background(), CreateSuperAdminCommand{
		Actor: "test", Email: "Admin@Example.com", Password: []byte("first-password-1"), MasterKey: f.mk,
	}); err != nil {
		t.Fatal(err)
	}
}

func ptr[T any](v T) *T { return &v }
