package identity

import (
	"errors"
	"testing"

	keys "sealr/backend/protocol/identity"
)

func TestMalformedEnrollment(t *testing.T) {
	if err := SetEnabled(t.Context(), nil, "invalid", true); !errors.Is(err, keys.ErrInvalid) {
		t.Fatal("invalid ID reached database")
	}
}
