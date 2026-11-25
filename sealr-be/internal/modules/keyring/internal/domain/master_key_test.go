package domain

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestMasterKeyEncodeParseRoundTrip(t *testing.T) {
	mk, err := GenerateMasterKey()
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseMasterKey([]byte("  " + mk.Encode() + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, mk) {
		t.Fatal("round trip mismatch")
	}
}

func TestParseMasterKeyRejectsMalformedInput(t *testing.T) {
	for _, in := range []string{"", "abc", "sealr-mk-v1:", "sealr-mk-v1:!!!", "sealr-mk-v1:AAAA"} {
		if _, err := ParseMasterKey([]byte(in)); !errors.Is(err, ErrInvalidMasterKey) {
			t.Errorf("ParseMasterKey(%q) = %v, want ErrInvalidMasterKey", in, err)
		}
	}
}

func TestMasterKeyIsRedactedWhenFormatted(t *testing.T) {
	mk, _ := GenerateMasterKey()
	secret := strings.TrimPrefix(mk.Encode(), masterKeyPrefix)
	for _, s := range []string{fmt.Sprint(mk), fmt.Sprintf("%v %s %#v", mk, mk, mk)} {
		if strings.Contains(s, secret) || !strings.Contains(s, "REDACTED") {
			t.Fatalf("key leaked in %q", s)
		}
	}
}
