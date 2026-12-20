package projects

import (
	"context"
	"errors"
	"testing"

	"sealr/backend/internal/testkit"
	domain "sealr/backend/protocol/projects"
)

type registry map[string]bool

func (r registry) RequireEnabled(_ context.Context, id string) error {
	if !r[id] {
		return domain.ErrDenied
	}
	return nil
}

type stream []domain.Event

func (s *stream) Load(context.Context, string) ([]domain.Event, error) { return *s, nil }

func (s *stream) Append(_ context.Context, seq int, e domain.Event) error {
	if seq != len(*s)+1 {
		return domain.ErrConflict
	}
	*s = append(*s, e)
	return nil
}

func TestMembershipLifecycle(t *testing.T) {
	owner, err := testkit.Generate()
	if err != nil {
		t.Fatal(err)
	}
	member, err := testkit.Generate()
	if err != nil {
		t.Fatal(err)
	}
	accounts := registry{owner.ID(): true}
	var log stream
	write := func(role string, k *testkit.Keys) error {
		e := domain.Event{Project: "demo", Role: role, Target: k.ID()}
		if len(log) > 0 {
			e.Parent = log[len(log)-1].ID()
		}
		e.Sign(owner)
		_, err := Execute(t.Context(), domain.Signed(owner, "demo", &e), accounts, &log)
		return err
	}
	if err = write(domain.Owner, owner); err != nil {
		t.Fatal(err)
	}
	if err = write(domain.Reader, member); !errors.Is(err, domain.ErrDenied) || len(log) != 1 {
		t.Fatal("enrolled disabled target")
	}
	accounts[member.ID()] = true
	if err = write(domain.Reader, member); err != nil {
		t.Fatal(err)
	}
	accounts[member.ID()] = false
	read := domain.Signed(member, "demo", nil)
	if got, err := Execute(t.Context(), read, accounts, &log); !errors.Is(err, domain.ErrDenied) || got != nil {
		t.Fatal("disabled member saw history")
	}
	if err = write(domain.Remove, member); err != nil {
		t.Fatal(err)
	}
	accounts[member.ID()] = true
	if got, err := Execute(t.Context(), read, accounts, &log); !errors.Is(err, domain.ErrDenied) || got != nil {
		t.Fatal("reactivation restored membership")
	}
}
