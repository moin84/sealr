package identity

import (
	"bytes"
	"testing"
)

func TestEncryptedIdentityBundle(t *testing.T) {
	exportKey := bytes.Repeat([]byte{0x6d}, 64)
	plain := []byte("synthetic private identity bundle")
	encrypted, err := EncryptBundle(exportKey, "acct_test_123", plain)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(encrypted, plain) {
		t.Fatal("encrypted bundle contains plaintext")
	}
	got, err := DecryptBundle(exportKey, "acct_test_123", encrypted)
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatal("identity bundle did not round trip")
	}
	if _, err = DecryptBundle(bytes.Repeat([]byte{0x7e}, 64), "acct_test_123", encrypted); err == nil {
		t.Fatal("accepted a different export key")
	}
	if _, err = DecryptBundle(exportKey, "acct_other", encrypted); err == nil {
		t.Fatal("accepted a different account")
	}
	encrypted[len(encrypted)-1] ^= 1
	if _, err = DecryptBundle(exportKey, "acct_test_123", encrypted); err == nil {
		t.Fatal("accepted a changed bundle")
	}
}
