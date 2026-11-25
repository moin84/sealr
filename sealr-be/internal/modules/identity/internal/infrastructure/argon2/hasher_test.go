package argon2

import (
	"strings"
	"testing"
)

// cheap keeps tests fast; production uses DefaultParams.
var cheap = Params{Memory: 1024, Time: 1, Threads: 1, SaltLen: 16, KeyLen: 32}

func TestHashVerify(t *testing.T) {
	h := New(cheap)
	encoded, err := h.Hash([]byte("correct horse battery"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(encoded, "$argon2id$v=19$m=1024,t=1,p=1$") {
		t.Fatalf("unexpected format %s", encoded)
	}
	if ok, err := h.Verify([]byte("correct horse battery"), encoded); err != nil || !ok {
		t.Fatalf("correct password: %v %v", ok, err)
	}
	if ok, _ := h.Verify([]byte("wrong horse battery"), encoded); ok {
		t.Fatal("wrong password verified")
	}
	again, _ := h.Hash([]byte("correct horse battery"))
	if again == encoded {
		t.Fatal("salt is not random")
	}
}

func TestVerifyAcceptsOtherParams(t *testing.T) {
	old, _ := New(cheap).Hash([]byte("pw-from-old-params"))
	if ok, err := New(DefaultParams).Verify([]byte("pw-from-old-params"), old); err != nil || !ok {
		t.Fatalf("got %v %v", ok, err)
	}
}

func TestVerifyRejectsMalformed(t *testing.T) {
	h := New(cheap)
	for _, s := range []string{"", "plain", "$argon2i$v=19$m=1,t=1,p=1$AA$AA", "$argon2id$v=18$m=1,t=1,p=1$AA$AA", "$argon2id$v=19$m=1,t=1,p=1$!!$AA"} {
		if _, err := h.Verify([]byte("x"), s); err == nil {
			t.Errorf("Verify accepted %q", s)
		}
	}
}
