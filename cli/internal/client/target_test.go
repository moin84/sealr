package client

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/moin84/sealr/cli/internal/api"
)

func folder(files ...string) api.Folder {
	f := api.Folder{Name: "prod"}
	for _, n := range files {
		f.Files = append(f.Files, api.EnvFile{Name: n})
	}
	return f
}

func TestPickFile(t *testing.T) {
	got, err := pickFile("app", folder(".env"), "")
	require.NoError(t, err)
	require.Equal(t, Target{"app", "prod", ".env"}, got, "single file is chosen automatically")

	got, err = pickFile("app", folder(".env.a", ".env.b"), ".env.b")
	require.NoError(t, err)
	require.Equal(t, ".env.b", got.File)

	_, err = pickFile("app", folder(".env.a", ".env.b"), "")
	require.ErrorContains(t, err, "choose one with -n")
	_, err = pickFile("app", folder(), "")
	require.ErrorContains(t, err, "no files yet")
	_, err = pickFile("app", folder(".env"), ".missing")
	require.ErrorContains(t, err, "not found")
}
