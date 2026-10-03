package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeServer(t *testing.T) {
	ok := map[string]string{
		"sealr.example.com":          "https://sealr.example.com",
		"https://sealr.example.com/": "https://sealr.example.com",
		"http://localhost:8080":      "http://localhost:8080",
		"http://127.0.0.1:8080":      "http://127.0.0.1:8080",
		"https://example.com/sealr/": "https://example.com/sealr",
	}
	for in, want := range ok {
		got, err := NormalizeServer(in)
		require.NoError(t, err, in)
		require.Equal(t, want, got)
	}
	for _, in := range []string{"", "http://sealr.example.com", "http://10.0.0.5", "ftp://x"} {
		_, err := NormalizeServer(in)
		require.Error(t, err, in)
	}
}
