package httpapi_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/moin84/sealr/backend/api"
)

const (
	proj   = "app"
	folder = "prod"
	file   = ".env.backend"
)

// setupFile creates project/folder/file and returns editor and viewer clients.
func setupFile(t *testing.T, e *env) (editor, viewer *api.ClientWithResponses) {
	ctx := context.Background()
	root, _ := e.setup()
	root.CreateProjectWithResponse(ctx, api.CreateProjectRequest{Name: "App"})
	root.CreateFolderWithResponse(ctx, proj, api.CreateFolderRequest{Name: folder})
	fr, err := root.CreateFileWithResponse(ctx, proj, folder, api.CreateFileRequest{Name: file})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, fr.StatusCode(), string(fr.Body))
	editor, _ = e.invite(root, "ed@example.com", "Ed", grant(proj, api.Editor))
	viewer, _ = e.invite(root, "vi@example.com", "Vi", grant(proj, api.Viewer))
	return editor, viewer
}

func secretsMap(t *testing.T, c *api.ClientWithResponses) (map[string]string, *uuid.UUID) {
	r, err := c.ListSecretsWithResponse(context.Background(), proj, folder, file)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, r.StatusCode(), string(r.Body))
	m := map[string]string{}
	for _, s := range r.JSON200.Secrets {
		m[s.Key] = s.Value
	}
	return m, r.JSON200.HeadCommitId
}

func commit(t *testing.T, c *api.ClientWithResponses, req api.CreateCommitRequest) *api.CreateCommitResponse {
	r, err := c.CreateCommitWithResponse(context.Background(), proj, folder, file, req)
	require.NoError(t, err)
	return r
}

func TestCommitsAndEncryptionAtRest(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	editor, viewer := setupFile(t, e)

	c1 := commit(t, editor, api.CreateCommitRequest{Changes: []api.Change{set("DATABASE_URL", "postgres://u:pa55@db/app"), set("API_KEY", "sk_live_SUPERSECRET")}})
	require.Equal(t, http.StatusOK, c1.StatusCode(), string(c1.Body))
	require.Equal(t, "Change 2 keys (add 2)", c1.JSON200.Commit.Message)

	got, head := secretsMap(t, viewer)
	require.Equal(t, map[string]string{"DATABASE_URL": "postgres://u:pa55@db/app", "API_KEY": "sk_live_SUPERSECRET"}, got)
	require.Equal(t, c1.JSON200.Commit.Id, *head)

	var leaks int
	require.NoError(t, e.pool.QueryRow(ctx, `SELECT count(*) FROM commit_entries WHERE position('SUPERSECRET'::bytea IN value_sealed) > 0`).Scan(&leaks))
	require.Zero(t, leaks, "plaintext must never reach the database")

	require.Equal(t, http.StatusForbidden, commit(t, viewer, api.CreateCommitRequest{Changes: []api.Change{set("X", "1")}}).StatusCode())
	require.False(t, commit(t, editor, api.CreateCommitRequest{Changes: []api.Change{set("API_KEY", "sk_live_SUPERSECRET")}}).JSON200.Changed)
	require.Equal(t, http.StatusBadRequest, commit(t, editor, api.CreateCommitRequest{Changes: []api.Change{del("NOPE")}}).StatusCode())
	require.Equal(t, http.StatusBadRequest, commit(t, editor, api.CreateCommitRequest{Changes: []api.Change{{Key: "A", Op: api.Set}}}).StatusCode())

	c2 := commit(t, editor, api.CreateCommitRequest{BaseCommitId: head, Changes: []api.Change{set("API_KEY", "sk_live_ROTATED")}})
	require.Equal(t, "Update API_KEY", c2.JSON200.Commit.Message)
	stale := commit(t, editor, api.CreateCommitRequest{BaseCommitId: head, Changes: []api.Change{set("API_KEY", "lost")}})
	require.Equal(t, http.StatusConflict, stale.StatusCode(), "stale base commit must be rejected")

	det, _ := viewer.GetCommitWithResponse(ctx, proj, folder, file, c2.JSON200.Commit.Id)
	require.Equal(t, "sk_live_SUPERSECRET", *det.JSON200.Changes[0].OldValue)
	require.Equal(t, "sk_live_ROTATED", *det.JSON200.Changes[0].NewValue)
	require.Equal(t, "Ed", det.JSON200.Author.Name)
}

func TestReplaceRevertAndKeyHistory(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	editor, viewer := setupFile(t, e)
	c1 := commit(t, editor, api.CreateCommitRequest{Changes: []api.Change{set("DATABASE_URL", "db"), set("API_KEY", "v1")}})
	c2 := commit(t, editor, api.CreateCommitRequest{Changes: []api.Change{set("API_KEY", "v2")}})

	rep, _ := editor.ReplaceSecretsWithResponse(ctx, proj, folder, file, api.ReplaceSecretsRequest{
		Message: ptr("push from file"), Secrets: []api.KeyValue{{Key: "API_KEY", Value: "v2"}, {Key: "NEW", Value: "1"}},
	})
	require.ElementsMatch(t, []api.ChangeSummary{{Key: "DATABASE_URL", Op: api.Delete}, {Key: "NEW", Op: api.Set}}, rep.JSON200.Commit.Changes)

	rv, _ := editor.RevertCommitWithResponse(ctx, proj, folder, file, rep.JSON200.Commit.Id)
	require.Equal(t, http.StatusOK, rv.StatusCode(), string(rv.Body))
	got, _ := secretsMap(t, viewer)
	require.Equal(t, map[string]string{"API_KEY": "v2", "DATABASE_URL": "db"}, got)

	rv2, _ := editor.RevertCommitWithResponse(ctx, proj, folder, file, c2.JSON200.Commit.Id)
	require.Equal(t, http.StatusOK, rv2.StatusCode())
	got, _ = secretsMap(t, viewer)
	require.Equal(t, "v1", got["API_KEY"])

	rv3, _ := editor.RevertCommitWithResponse(ctx, proj, folder, file, c1.JSON200.Commit.Id)
	require.Equal(t, http.StatusConflict, rv3.StatusCode(), "revert must not clobber later changes")

	kh, _ := viewer.GetKeyHistoryWithResponse(ctx, proj, folder, file, "API_KEY")
	var vals []string
	for _, en := range kh.JSON200.Entries {
		vals = append(vals, *en.Value)
	}
	require.Equal(t, []string{"v1", "v2", "v1"}, vals)
}
