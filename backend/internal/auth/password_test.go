package auth

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPasswordHashing(t *testing.T) {
	hasher, err := NewHasher(DefaultParams)
	require.NoError(t, err)
	h, err := hasher.Hash("correct horse battery staple")
	require.NoError(t, err)
	require.Contains(t, h, "$argon2id$")

	ok, err := VerifyPassword("correct horse battery staple", h)
	require.NoError(t, err)
	require.True(t, ok)

	ok, err = VerifyPassword("wrong", h)
	require.NoError(t, err)
	require.False(t, ok)

	h2, _ := hasher.Hash("correct horse battery staple")
	require.NotEqual(t, h, h2, "salts must differ")

	_, err = VerifyPassword("x", "$bcrypt$nope")
	require.ErrorIs(t, err, ErrInvalidHash)
}

func TestHashesSurviveParamChange(t *testing.T) {
	old, err := NewHasher(Params{MemoryKiB: 19 * 1024, Iterations: 2, Parallelism: 1})
	require.NoError(t, err)
	h, err := old.Hash("pw")
	require.NoError(t, err)
	_, err = NewHasher(DefaultParams)
	require.NoError(t, err)
	ok, err := VerifyPassword("pw", h)
	require.NoError(t, err)
	require.True(t, ok)
}

func TestParamsBelowMinimumRejected(t *testing.T) {
	_, err := NewHasher(Params{MemoryKiB: 1024, Iterations: 1, Parallelism: 1})
	require.Error(t, err)
}

func TestTokens(t *testing.T) {
	tok, hash, err := NewToken("sealr_", 32)
	require.NoError(t, err)
	require.Contains(t, tok, "sealr_")
	require.Equal(t, hash, HashToken(tok))

	tok2, _, _ := NewToken("sealr_", 32)
	require.NotEqual(t, tok, tok2)
}

func TestEqualSecret(t *testing.T) {
	require.True(t, EqualSecret("abc", "abc"))
	require.False(t, EqualSecret("abc", "abd"))
	require.False(t, EqualSecret("abc", "abcd"))
}
