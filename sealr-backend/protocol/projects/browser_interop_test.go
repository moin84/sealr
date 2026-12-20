package projects

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"testing"

	"filippo.io/age"
	"sealr/backend/protocol/identity"
)

type browserInteropFixture struct {
	AccountID         string          `json:"accountID"`
	ExportKey         string          `json:"exportKey"`
	EncryptedBundle   string          `json:"encryptedBundle"`
	Identity          string          `json:"identity"`
	EncryptionPrivate string          `json:"encryptionPrivate"`
	Project           string          `json:"project"`
	Environment       string          `json:"environment"`
	ProjectKey        string          `json:"projectKey"`
	Plaintext         string          `json:"plaintext"`
	Snapshot          string          `json:"snapshot"`
	KeyEnvelope       string          `json:"keyEnvelope"`
	SignatureMessage  string          `json:"signatureMessage"`
	Signature         string          `json:"signature"`
	SignedRequest     json.RawMessage `json:"signedRequest"`
	RequestPayload    string          `json:"requestPayload"`
}

func decodeFixtureBytes(t *testing.T, value string) []byte {
	t.Helper()
	decoded, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		t.Fatal(err)
	}
	return decoded
}

func TestBrowserCryptoInterop(t *testing.T) {
	path := os.Getenv("SEALR_BROWSER_INTEROP_FIXTURE")
	if path == "" {
		t.Skip("run tests/browser-crypto-interop.sh to generate a synthetic browser fixture")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixture browserInteropFixture
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	key := decodeFixtureBytes(t, fixture.ProjectKey)
	plain := decodeFixtureBytes(t, fixture.Plaintext)
	opened, err := DecryptSnapshot(key, fixture.Project, fixture.Environment, decodeFixtureBytes(t, fixture.Snapshot))
	if err != nil || string(opened) != string(plain) {
		t.Fatalf("browser snapshot did not decrypt: %v", err)
	}
	identityPrivate, err := age.ParseX25519Identity(fixture.EncryptionPrivate)
	if err != nil {
		t.Fatal(err)
	}
	openedKey, err := UnwrapProjectKey(decodeFixtureBytes(t, fixture.KeyEnvelope), fixture.Project, fixture.Identity, identityPrivate)
	if err != nil || string(openedKey) != string(key) {
		t.Fatalf("browser key envelope did not open: %v", err)
	}
	if !identity.Verify(fixture.Identity, decodeFixtureBytes(t, fixture.SignatureMessage), decodeFixtureBytes(t, fixture.Signature)) {
		t.Fatal("browser signature did not verify")
	}
	var request Request
	if err := json.Unmarshal(fixture.SignedRequest, &request); err != nil || !request.Valid(request.Time) {
		if string(request.payload()) != fixture.RequestPayload {
			t.Fatalf("request payload differs\nGo: %s\nJS: %s", request.payload(), fixture.RequestPayload)
		}
		t.Fatalf("browser signed request did not verify: %v", err)
	}
	state := New(fixture.Project)
	if err := state.Apply(*request.Append); err != nil {
		t.Fatalf("browser project creation event did not validate: %v", err)
	}
	bundle, err := identity.DecryptBundle(decodeFixtureBytes(t, fixture.ExportKey), fixture.AccountID, decodeFixtureBytes(t, fixture.EncryptedBundle))
	if err != nil || len(bundle) < len("sealr/account-identity/v1\n") {
		t.Fatalf("browser account bundle did not decrypt: %v", err)
	}
}
