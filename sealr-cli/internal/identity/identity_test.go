package identity

import (
	"bytes"
	"crypto/ed25519"
	"testing"
)

func TestRecipients(t *testing.T) {
	a, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	b, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	to := a.decrypt.Recipient()
	plain := []byte("SYNTHETIC_NAME=test-value")
	data, err := Encrypt(plain, to)
	if err != nil || bytes.Contains(data, plain) {
		t.Fatal("encryption")
	}
	if _, err = b.Decrypt(data, 100); err == nil {
		t.Fatal("nonrecipient")
	}
	got, err := a.Decrypt(data, 100)
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatal("round trip")
	}
	data[len(data)-1] ^= 1
	if _, err = a.Decrypt(data, 100); err == nil {
		t.Fatal("corrupt file")
	}
}

func TestPortableIdentityBundle(t *testing.T) {
	original, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := original.ExportBundle()
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(bundle, []byte("SYNTHETIC_SECRET")) {
		t.Fatal("unexpected plaintext secret in identity bundle")
	}
	imported, err := ImportBundle(bundle)
	if err != nil || imported.ID() != original.ID() {
		t.Fatal("portable identity did not round trip")
	}
	message := []byte("sealr signed change")
	if !ed25519.Verify([]byte(imported.signing.Public().(ed25519.PublicKey)), message, imported.Sign(message)) {
		t.Fatal("imported signing key is invalid")
	}
	if _, err := ImportBundle(append(bundle, 0)); err == nil {
		t.Fatal("accepted trailing data")
	}
}

func TestAccountAndProjectSecretCryptoFlow(t *testing.T) {
	exportKey := bytes.Repeat([]byte{0x29}, 64)
	original, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	encryptedIdentity, err := original.ProtectAccountIdentity(exportKey, "acct_synthetic")
	if err != nil {
		t.Fatal(err)
	}
	unlocked, err := UnlockAccountIdentity(exportKey, "acct_synthetic", encryptedIdentity)
	if err != nil || unlocked.ID() != original.ID() {
		t.Fatal("account identity did not unlock")
	}
	projectKey := bytes.Repeat([]byte{0x42}, 32)
	envelope, err := unlocked.WrapProjectKey("payments", projectKey)
	if err != nil {
		t.Fatal(err)
	}
	openedKey, err := unlocked.UnwrapProjectKey("payments", envelope)
	if err != nil || !bytes.Equal(openedKey, projectKey) {
		t.Fatal("project key grant did not round trip")
	}
	plaintext := []byte("API_TOKEN=SYNTHETIC_VALUE\n")
	ciphertext, err := EncryptSnapshot(openedKey, "payments", "production", plaintext)
	if err != nil || bytes.Contains(ciphertext, plaintext) {
		t.Fatal("secret snapshot was not encrypted")
	}
	opened, err := DecryptSnapshot(openedKey, "payments", "production", ciphertext)
	if err != nil || !bytes.Equal(opened, plaintext) {
		t.Fatal("secret snapshot did not decrypt")
	}
	if _, err := UnlockAccountIdentity(bytes.Repeat([]byte{0x93}, 64), "acct_synthetic", encryptedIdentity); err == nil {
		t.Fatal("wrong password export key unlocked identity")
	}
}
