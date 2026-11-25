package application

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"testing"

	"sealr/internal/modules/identity/internal/domain"
	"sealr/internal/modules/keyring"
)

func TestCreateSuperAdmin(t *testing.T) {
	f := newFixture(t)
	res, err := f.svc.Create(context.Background(), CreateSuperAdminCommand{
		Actor: "test", Email: "Admin@Example.com", Password: []byte("first-password-1"), MasterKey: f.mk,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.SuperAdmin.Email != "admin@example.com" || !res.KeyringCreated {
		t.Fatalf("unexpected result %+v", res)
	}
	if f.users.admin.PasswordHash != "h:first-password-1" {
		t.Fatal("password not hashed through the hasher")
	}
	if len(f.audit.events) != 1 || f.audit.events[0].Action != ActionSuperAdminCreated {
		t.Fatalf("audit events = %+v", f.audit.events)
	}
}

func TestCreateSuperAdminRejections(t *testing.T) {
	ctx := context.Background()
	valid := CreateSuperAdminCommand{Actor: "test", Email: "a@b.co", Password: []byte("long-enough-pass"), MasterKey: bytes.Repeat([]byte{7}, 32)}

	cases := map[string]struct {
		mutate func(*CreateSuperAdminCommand)
		setup  func(*fixture)
		want   error
	}{
		"invalid email":  {mutate: func(c *CreateSuperAdminCommand) { c.Email = "nope" }, want: domain.ErrInvalidEmail},
		"weak password":  {mutate: func(c *CreateSuperAdminCommand) { c.Password = []byte("short") }, want: domain.ErrWeakPassword},
		"already exists": {setup: func(f *fixture) { f.create(t) }, want: domain.ErrSuperAdminExists},
		"keyring exists with another key": {
			setup: func(f *fixture) { f.kr.key = bytes.Repeat([]byte{9}, 32) },
			want:  keyring.ErrWrongMasterKey,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			if tc.setup != nil {
				tc.setup(f)
			}
			cmd := valid
			if tc.mutate != nil {
				tc.mutate(&cmd)
			}
			if _, err := f.svc.Create(ctx, cmd); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestUpdateSuperAdmin(t *testing.T) {
	ctx := context.Background()

	t.Run("email and password", func(t *testing.T) {
		f := newFixture(t)
		f.create(t)
		res, err := f.svc.Update(ctx, UpdateSuperAdminCommand{
			Actor: "test", MasterKey: f.mk, Email: ptr("Root@Example.org"), Password: []byte("second-password-2"),
		})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(res.Changed, []string{FieldEmail, FieldPassword}) || res.SuperAdmin.Email != "root@example.org" {
			t.Fatalf("result = %+v", res)
		}
		last := f.audit.events[len(f.audit.events)-1]
		if last.Action != ActionSuperAdminUpdated || last.Details["previous_email"] != "admin@example.com" {
			t.Fatalf("audit = %+v", last)
		}
		for _, v := range last.Details {
			if s, ok := v.(string); ok && s == "second-password-2" {
				t.Fatal("password leaked into audit details")
			}
		}
	})

	t.Run("wrong master key changes nothing", func(t *testing.T) {
		f := newFixture(t)
		f.create(t)
		_, err := f.svc.Update(ctx, UpdateSuperAdminCommand{Actor: "test", MasterKey: bytes.Repeat([]byte{1}, 32), Email: ptr("x@y.co")})
		if !errors.Is(err, keyring.ErrWrongMasterKey) {
			t.Fatalf("got %v", err)
		}
		if f.users.admin.Email != "admin@example.com" || len(f.audit.events) != 1 {
			t.Fatal("state changed despite wrong key")
		}
	})

	t.Run("same password rejected", func(t *testing.T) {
		f := newFixture(t)
		f.create(t)
		_, err := f.svc.Update(ctx, UpdateSuperAdminCommand{Actor: "test", MasterKey: f.mk, Password: []byte("first-password-1")})
		if !errors.Is(err, domain.ErrPasswordUnchanged) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("same email is a no-op", func(t *testing.T) {
		f := newFixture(t)
		f.create(t)
		res, err := f.svc.Update(ctx, UpdateSuperAdminCommand{Actor: "test", MasterKey: f.mk, Email: ptr("ADMIN@example.com")})
		if err != nil || len(res.Changed) != 0 || len(f.audit.events) != 1 {
			t.Fatalf("res=%+v err=%v events=%d", res, err, len(f.audit.events))
		}
	})

	t.Run("no super admin", func(t *testing.T) {
		f := newFixture(t)
		f.kr.key = f.mk
		_, err := f.svc.Update(ctx, UpdateSuperAdminCommand{Actor: "test", MasterKey: f.mk, Email: ptr("x@y.co")})
		if !errors.Is(err, domain.ErrSuperAdminNotFound) {
			t.Fatalf("got %v", err)
		}
	})
}
