package httpapi_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/moin84/sealr/backend/api"
)

func TestGateAndOneTimeSetup(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	anon := e.client("")

	st, err := anon.GetStatusWithResponse(ctx)
	require.NoError(t, err)
	require.False(t, st.JSON200.Initialized)

	for _, path := range []string{"/api/v1/projects", "/api/v1/auth/login", "/api/v1/me", "/api/v1/invitations/lookup"} {
		res, err := http.Post(e.url+path, "application/json", strings.NewReader(`{}`))
		require.NoError(t, err)
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		require.Equal(t, http.StatusForbidden, res.StatusCode, path)
		require.Equal(t, "No access", errMsg(body), path)
	}

	bad, err := anon.VerifySetupCodeWithResponse(ctx, api.SetupVerifyRequest{Code: "nope"})
	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, bad.StatusCode())
	require.Equal(t, "wrong code, check again", bad.JSONDefault.Error)

	good, err := anon.VerifySetupCodeWithResponse(ctx, api.SetupVerifyRequest{Code: setupCode})
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, good.StatusCode())

	root, user := e.setup()
	require.True(t, user.IsSuperAdmin)
	me, err := root.GetMeWithResponse(ctx)
	require.NoError(t, err)
	require.Equal(t, "Acme", me.JSON200.OrganizationName)

	again, err := anon.SetupWithResponse(ctx, api.SetupRequest{
		Code: setupCode, Name: "Evil", Email: "x@example.com", Password: "another-password-1", OrganizationName: "Evil",
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, again.StatusCode())

	p, err := anon.ListProjectsWithResponse(ctx)
	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, p.StatusCode(), "after setup, anonymous calls are 401")
}

func TestValidationRejectsBadInput(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	root, _ := e.setup()
	_, err := root.CreateProjectWithResponse(ctx, api.CreateProjectRequest{Name: "App"})
	require.NoError(t, err)

	f, err := root.CreateFolderWithResponse(ctx, "app", api.CreateFolderRequest{Name: "../etc"})
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, f.StatusCode())

	short, err := e.client("").AcceptInvitationWithResponse(ctx, api.AcceptInvitationRequest{Code: "x", Name: "n", Password: "short"})
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, short.StatusCode())
}
