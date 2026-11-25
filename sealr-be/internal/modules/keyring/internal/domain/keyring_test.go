package domain

import (
	"bytes"
	"errors"
	"testing"
)

func TestKeyringUnwrapReturnsRootKey(t *testing.T) {
	mk, _ := GenerateMasterKey()
	kr, root, err := NewKeyring(mk)
	if err != nil {
		t.Fatal(err)
	}
	got, err := kr.Unwrap(mk)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, root) {
		t.Fatal("unwrapped root key differs")
	}
}

func TestKeyringVerifyRejects(t *testing.T) {
	mk, _ := GenerateMasterKey()
	kr, _, _ := NewKeyring(mk)

	t.Run("wrong master key", func(t *testing.T) {
		other, _ := GenerateMasterKey()
		if err := kr.Verify(other); !errors.Is(err, ErrWrongMasterKey) {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("tampered ciphertext", func(t *testing.T) {
		tampered := kr
		tampered.WrappedRootKey = bytes.Clone(kr.WrappedRootKey)
		tampered.WrappedRootKey[len(tampered.WrappedRootKey)-1] ^= 1
		if err := tampered.Verify(mk); !errors.Is(err, ErrWrongMasterKey) {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("unsupported version", func(t *testing.T) {
		future := kr
		future.Version = 99
		if err := future.Verify(mk); !errors.Is(err, ErrUnsupportedKeyring) {
			t.Fatalf("got %v", err)
		}
	})
}
