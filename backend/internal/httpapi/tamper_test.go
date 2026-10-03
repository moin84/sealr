package httpapi_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/moin84/sealr/backend/api"
)

func TestHistoryIsAppendOnlyAndTamperEvident(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	editor, viewer := setupFile(t, e)
	commit(t, editor, api.CreateCommitRequest{Changes: []api.Change{set("A", "1")}})
	c2 := commit(t, editor, api.CreateCommitRequest{Changes: []api.Change{set("A", "2")}})

	v, _ := viewer.VerifyHistoryWithResponse(ctx, proj, folder, file)
	require.True(t, v.JSON200.Valid)
	require.Equal(t, 2, v.JSON200.CommitsChecked)

	_, err := e.pool.Exec(ctx, `UPDATE commits SET message = 'forged'`)
	require.ErrorContains(t, err, "append-only")

	// Someone with DB superuser access bypasses the trigger: detected.
	_, err = e.pool.Exec(ctx, `ALTER TABLE commits DISABLE TRIGGER commits_no_update`)
	require.NoError(t, err)
	_, err = e.pool.Exec(ctx, `UPDATE commits SET message = 'forged' WHERE id = $1`, c2.JSON200.Commit.Id)
	require.NoError(t, err)
	v, _ = viewer.VerifyHistoryWithResponse(ctx, proj, folder, file)
	require.False(t, v.JSON200.Valid)
	require.Equal(t, c2.JSON200.Commit.Id, *v.JSON200.BrokenAt)
}

func TestCiphertextCannotBeMoved(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	editor, viewer := setupFile(t, e)
	commit(t, editor, api.CreateCommitRequest{Changes: []api.Change{set("A", "alpha"), set("B", "bravo")}})

	_, err := e.pool.Exec(ctx, `ALTER TABLE commit_entries DISABLE TRIGGER commit_entries_no_update`)
	require.NoError(t, err)
	_, err = e.pool.Exec(ctx, `UPDATE commit_entries a SET value_sealed = b.value_sealed
		FROM commit_entries b WHERE a.commit_id = b.commit_id AND a.key = 'A' AND b.key = 'B'`)
	require.NoError(t, err)

	r, err := viewer.ListSecretsWithResponse(ctx, proj, folder, file)
	require.NoError(t, err)
	require.Equal(t, http.StatusInternalServerError, r.StatusCode(), "a swapped ciphertext must fail authentication")
}
