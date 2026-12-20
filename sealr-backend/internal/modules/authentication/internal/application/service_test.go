package authentication

import (
	"context"
	"errors"
	"testing"

	"sealr/backend/internal/testkit"
	"sealr/backend/protocol/projects"
)

type checks struct {
	disabled bool
	nonce    string
	expires  int64
}

func (c *checks) RequireEnabled(context.Context, string) error {
	if c.disabled {
		return projects.ErrDenied
	}
	return nil
}

func (c *checks) Claim(_ context.Context, n string, expires, now int64) error {
	if n == c.nonce {
		return projects.ErrDenied
	}
	c.nonce, c.expires = n, expires
	return nil
}

func TestProof(t *testing.T) {
	k, err := testkit.Generate()
	if err != nil {
		t.Fatal(err)
	}
	r := projects.Signed(k, "demo", nil)
	if _, err := Verify(r, r.Time+projects.RequestWindow+1); !errors.Is(err, ErrUnverified) {
		t.Fatal("expired signature")
	}
	proof, err := Verify(r, r.Time)
	if err != nil {
		t.Fatal(err)
	}
	c := &checks{disabled: true}
	if err = proof.Consume(t.Context(), c, c); !errors.Is(err, projects.ErrDenied) || c.nonce != "" {
		t.Fatal("disabled account consumed nonce")
	}
	c.disabled = false
	if err = proof.Consume(t.Context(), c, c); err != nil || c.nonce != r.Nonce || c.expires != r.Time+projects.RequestWindow {
		t.Fatal("wrong nonce scope")
	}
	if err = proof.Consume(t.Context(), c, c); !errors.Is(err, projects.ErrDenied) {
		t.Fatal("replay")
	}
}
