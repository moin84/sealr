package projects

import (
	"errors"
	"testing"
	"time"

	"sealr/backend/internal/testkit"
)

func TestAuthorityAndCheckpoint(t *testing.T) {
	owner := mustKey(t)
	member := mustKey(t)
	init := Event{Project: "app", Target: owner.ID(), Role: Owner}
	init.Sign(owner)
	grant := Event{Project: "app", Parent: init.ID(), Role: Reader, Target: member.ID()}
	grant.Sign(owner)
	log := []Event{init, grant}
	state, err := Replay("app", log, init.ID())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Replay("app", log[:1], grant.ID()); err == nil {
		t.Fatal("accepted stale checkpoint")
	}
	if _, err = Replay("other", log, ""); err == nil {
		t.Fatal("cross-project event")
	}

	cipher, err := testkit.Encrypt([]byte("TEST=1"), owner)
	if err != nil {
		t.Fatal(err)
	}
	change := Event{Project: "app", Parent: grant.ID(), Files: map[string][]byte{"production": cipher}}
	change.Sign(member)
	if !errors.Is(state.Apply(change), ErrDenied) {
		t.Fatal("reader wrote")
	}
	change.Sign(owner)
	altered := change
	altered.Files = map[string][]byte{"development": cipher}
	if state.Apply(altered) == nil {
		t.Fatal("signature mismatch accepted")
	}
	if err = state.Apply(change); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(state.Apply(change), ErrConflict) {
		t.Fatal("replay")
	}
	remove := Event{Project: "app", Parent: change.ID(), Target: member.ID(), Role: Remove, Files: change.Files}
	remove.Sign(owner)
	if state.Apply(remove) == nil {
		t.Fatal("unchanged snapshot accepted")
	}
}

func mustKey(t *testing.T) *testkit.Keys {
	t.Helper()
	k, err := testkit.Generate()
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestRequestBinding(t *testing.T) {
	k := mustKey(t)
	req := Signed(k, "app", nil)
	if !req.Valid(time.Now().Unix()) || req.Valid(req.Time+61) || req.Valid(req.Time-61) {
		t.Fatal("request window")
	}
	req.Project = "other"
	if req.Valid(req.Time) {
		t.Fatal("project substitution")
	}
}
