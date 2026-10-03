package crypto

import (
	"bytes"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func testKeyring(t *testing.T) *Keyring {
	t.Helper()
	mk, err := GenerateMasterKey()
	require.NoError(t, err)
	kr, err := NewKeyring(mk)
	require.NoError(t, err)
	require.Equal(t, make([]byte, KeySize), mk, "caller's copy of the master key must be wiped")
	return kr
}

func TestSealOpenRoundTrip(t *testing.T) {
	key, _ := GenerateMasterKey()
	aad := []byte("ctx")
	for _, pt := range [][]byte{{}, []byte("x"), bytes.Repeat([]byte("secret"), 10000)} {
		sealed, err := Seal(key, pt, aad)
		require.NoError(t, err)
		require.Len(t, sealed, len(pt)+sealedExtra)
		got, err := Open(key, sealed, aad)
		require.NoError(t, err)
		require.Equal(t, string(pt), string(got))
	}
}

func TestSealUsesFreshNonce(t *testing.T) {
	key, _ := GenerateMasterKey()
	a, _ := Seal(key, []byte("same"), nil)
	b, _ := Seal(key, []byte("same"), nil)
	require.NotEqual(t, a, b)
}

func TestOpenRejectsTampering(t *testing.T) {
	key, _ := GenerateMasterKey()
	sealed, _ := Seal(key, []byte("hunter2"), []byte("aad"))

	for i := range sealed {
		mod := bytes.Clone(sealed)
		mod[i] ^= 0x01
		_, err := Open(key, mod, []byte("aad"))
		require.Error(t, err, "flipping byte %d must fail", i)
	}

	_, err := Open(key, sealed, []byte("other-aad"))
	require.ErrorIs(t, err, ErrDecryption)

	other, _ := GenerateMasterKey()
	_, err = Open(other, sealed, []byte("aad"))
	require.ErrorIs(t, err, ErrDecryption)

	_, err = Open(key, sealed[:10], []byte("aad"))
	require.ErrorIs(t, err, ErrMalformed)
}

func TestKeySizeEnforced(t *testing.T) {
	_, err := Seal(make([]byte, 16), []byte("x"), nil)
	require.ErrorIs(t, err, ErrKeySize)
	_, err = NewKeyring(make([]byte, 31))
	require.ErrorIs(t, err, ErrKeySize)
}

func TestSecretAADBindsLocation(t *testing.T) {
	kr := testKeyring(t)
	project, file, commit := uuid.New(), uuid.New(), uuid.New()
	wrapped, err := kr.NewWrappedDEK(project)
	require.NoError(t, err)
	dek, err := kr.UnwrapDEK(wrapped, project)
	require.NoError(t, err)
	defer dek.Destroy()

	sealed, err := dek.Seal([]byte("v"), SecretAAD(project, file, commit, "API_KEY"))
	require.NoError(t, err)

	got, err := dek.Open(sealed, SecretAAD(project, file, commit, "API_KEY"))
	require.NoError(t, err)
	require.Equal(t, "v", string(got))

	// Moving the ciphertext to another key, commit, file or project must fail.
	for _, aad := range [][]byte{
		SecretAAD(project, file, commit, "OTHER"),
		SecretAAD(project, file, uuid.New(), "API_KEY"),
		SecretAAD(project, uuid.New(), commit, "API_KEY"),
		SecretAAD(uuid.New(), file, commit, "API_KEY"),
	} {
		_, err := dek.Open(sealed, aad)
		require.ErrorIs(t, err, ErrDecryption)
	}
}

func TestDEKBoundToProject(t *testing.T) {
	kr := testKeyring(t)
	p := uuid.New()
	wrapped, err := kr.NewWrappedDEK(p)
	require.NoError(t, err)
	_, err = kr.UnwrapDEK(wrapped, uuid.New())
	require.ErrorIs(t, err, ErrDecryption)
}

func TestRewrapToNewMasterKey(t *testing.T) {
	oldKR, newKR := testKeyring(t), testKeyring(t)
	require.NotEqual(t, oldKR.ID(), newKR.ID())
	p := uuid.New()

	wrapped, _ := oldKR.NewWrappedDEK(p)
	dek, _ := oldKR.UnwrapDEK(wrapped, p)
	aad := SecretAAD(p, uuid.New(), uuid.New(), "K")
	sealed, _ := dek.Seal([]byte("value"), aad)
	dek.Destroy()

	rewrapped, err := oldKR.Rewrap(wrapped, p, newKR)
	require.NoError(t, err)

	_, err = oldKR.UnwrapDEK(rewrapped, p)
	require.Error(t, err, "old master key must no longer unwrap")

	dek2, err := newKR.UnwrapDEK(rewrapped, p)
	require.NoError(t, err)
	defer dek2.Destroy()
	got, err := dek2.Open(sealed, aad)
	require.NoError(t, err, "existing ciphertexts stay readable after rotation")
	require.Equal(t, "value", string(got))
}
