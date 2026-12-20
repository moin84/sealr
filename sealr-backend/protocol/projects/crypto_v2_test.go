package projects

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"testing"
	"time"

	"filippo.io/age"
)

type clientIdentity struct {
	signing ed25519.PrivateKey
	decrypt *age.X25519Identity
}

func newClientIdentity(t *testing.T) clientIdentity {
	t.Helper()
	_, signing, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	decrypt, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	return clientIdentity{signing: signing, decrypt: decrypt}
}

func (k clientIdentity) ID() string {
	return identityFormat(k.signing.Public().(ed25519.PublicKey), k.decrypt.Recipient())
}

func (k clientIdentity) Sign(data []byte) []byte { return ed25519.Sign(k.signing, data) }

func identityFormat(key ed25519.PublicKey, recipient *age.X25519Recipient) string {
	return fmt.Sprintf("%x.%s", key, recipient.String())
}

func TestSnapshotV2AuthenticatesProjectAndEnvironment(t *testing.T) {
	key := bytes.Repeat([]byte{0x42}, ProjectKeySize)
	plain := []byte("API_TOKEN=SYNTHETIC\n")
	encrypted, err := EncryptSnapshot(key, "payments", "production", plain)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(encrypted, plain) {
		t.Fatal("snapshot contains plaintext")
	}
	got, err := DecryptSnapshot(key, "payments", "production", encrypted)
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatal("snapshot did not decrypt")
	}
	if _, err = DecryptSnapshot(key, "other", "production", encrypted); err == nil {
		t.Fatal("accepted a different project")
	}
	if _, err = DecryptSnapshot(key, "payments", "staging", encrypted); err == nil {
		t.Fatal("accepted a different environment")
	}
	changed := append([]byte(nil), encrypted...)
	changed[len(changed)-1] ^= 1
	if _, err = DecryptSnapshot(key, "payments", "production", changed); err == nil {
		t.Fatal("accepted changed ciphertext")
	}
}

func TestProjectKeyV2IsOnlyOpenableByIntendedIdentity(t *testing.T) {
	owner := newClientIdentity(t)
	other := newClientIdentity(t)
	projectKey := bytes.Repeat([]byte{0x5a}, ProjectKeySize)
	envelope, err := WrapProjectKey("payments", owner.ID(), projectKey)
	if err != nil {
		t.Fatal(err)
	}
	got, err := UnwrapProjectKey(envelope, "payments", owner.ID(), owner.decrypt)
	if err != nil || !bytes.Equal(got, projectKey) {
		t.Fatal("intended member could not open project key")
	}
	if _, err = UnwrapProjectKey(envelope, "payments", other.ID(), other.decrypt); err == nil {
		t.Fatal("other identity opened project key")
	}
	if _, err = UnwrapProjectKey(envelope, "other", owner.ID(), owner.decrypt); err == nil {
		t.Fatal("project substitution was accepted")
	}
}

func TestProjectKeyV2MembershipAndRotation(t *testing.T) {
	admin := newClientIdentity(t)
	secondAdmin := newClientIdentity(t)
	viewer := newClientIdentity(t)
	key := bytes.Repeat([]byte{0x31}, ProjectKeySize)
	initialWrap, err := WrapProjectKey("payments", admin.ID(), key)
	if err != nil {
		t.Fatal(err)
	}
	state := New("payments")
	create := Event{Project: "payments", Version: 2, Time: time.Now().Unix(), Kind: CreateKind,
		Target: admin.ID(), Role: Admin, KeyGrants: []KeyGrant{{Member: admin.ID(), Envelope: initialWrap}}}
	create.Sign(admin)
	if err = state.Apply(create); err != nil {
		t.Fatal(err)
	}

	current := []byte("API_TOKEN=old\n")
	first, err := EncryptSnapshot(key, "payments", "production", current)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := Event{Project: "payments", Parent: state.Head, Author: admin.ID(), Version: 2,
		Time: time.Now().Unix(), Kind: SnapshotKind, Environment: "production", Files: map[string][]byte{"production": first}}
	snapshot.Sign(admin)
	if err = state.Apply(snapshot); err != nil {
		t.Fatal(err)
	}

	for _, member := range []clientIdentity{secondAdmin, viewer} {
		wrap, wrapErr := WrapProjectKey("payments", member.ID(), key)
		if wrapErr != nil {
			t.Fatal(wrapErr)
		}
		role := Viewer
		if member.ID() == secondAdmin.ID() {
			role = Admin
		}
		grant := Event{Project: "payments", Parent: state.Head, Author: admin.ID(), Version: 2,
			Time: time.Now().Unix(), Kind: GrantKind, Target: member.ID(), Role: role,
			KeyGrants: []KeyGrant{{Member: member.ID(), Envelope: wrap}}}
		grant.Sign(admin)
		if err = state.Apply(grant); err != nil {
			t.Fatal(err)
		}
	}

	viewerWrite := Event{Project: "payments", Parent: state.Head, Author: viewer.ID(), Version: 2,
		Time: time.Now().Unix(), Kind: SnapshotKind, Environment: "production", Files: map[string][]byte{"production": first}}
	viewerWrite.Sign(viewer)
	if state.Apply(viewerWrite) == nil {
		t.Fatal("viewer wrote a secret")
	}

	rotatedKey := bytes.Repeat([]byte{0x73}, ProjectKeySize)
	updated := []byte("API_TOKEN=new\n")
	rotatedSnapshot, err := EncryptSnapshot(rotatedKey, "payments", "production", updated)
	if err != nil {
		t.Fatal(err)
	}
	remaining := []clientIdentity{admin, secondAdmin}
	grants := make([]KeyGrant, 0, len(remaining))
	for _, member := range remaining {
		wrap, wrapErr := WrapProjectKey("payments", member.ID(), rotatedKey)
		if wrapErr != nil {
			t.Fatal(wrapErr)
		}
		grants = append(grants, KeyGrant{Member: member.ID(), Envelope: wrap})
	}
	remove := Event{Project: "payments", Parent: state.Head, Author: admin.ID(), Version: 2,
		Time: time.Now().Unix(), Kind: RemoveKind, Target: viewer.ID(), Role: Remove,
		Files: map[string][]byte{"production": rotatedSnapshot}, KeyGrants: grants}
	remove.Sign(admin)
	if err = state.Apply(remove); err != nil {
		t.Fatal(err)
	}
	if state.Members[viewer.ID()] != "" || state.KeyGrants[viewer.ID()] != nil {
		t.Fatal("removed member retained active access")
	}
	plain, err := DecryptSnapshot(rotatedKey, "payments", "production", state.Files["production"])
	if err != nil || !bytes.Equal(plain, updated) {
		t.Fatal("remaining project state did not decrypt")
	}
}
