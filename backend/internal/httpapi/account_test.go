package httpapi_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/moin84/sealr/backend/api"
)

func TestSetupStoresName(t *testing.T) {
	e := newEnv(t)
	_, user := e.setup()
	require.Equal(t, "Root Admin", user.Name)

	resp, err := e.client("").SetupWithResponse(context.Background(), api.SetupRequest{
		Code: setupCode, Name: "   ", Email: "a@example.com", Password: "super-secret-password", OrganizationName: "X",
	})
	require.NoError(t, err)
	require.NotEqual(t, http.StatusCreated, resp.StatusCode())
}

func TestUpdateName(t *testing.T) {
	e := newEnv(t)
	root, _ := e.setup()
	ctx := context.Background()

	resp, err := root.UpdateProfileWithResponse(ctx, api.UpdateProfileRequest{Name: "  Jane Doe  "})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode(), string(resp.Body))
	require.Equal(t, "Jane Doe", resp.JSON200.Name)

	me, err := root.GetMeWithResponse(ctx)
	require.NoError(t, err)
	require.Equal(t, "Jane Doe", me.JSON200.User.Name)

	bad, err := root.UpdateProfileWithResponse(ctx, api.UpdateProfileRequest{Name: "a\x00b"})
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, bad.StatusCode())
}

func TestChangeEmail(t *testing.T) {
	e := newEnv(t)
	root, _ := e.setup()
	ctx := context.Background()
	_, err := root.CreateProjectWithResponse(ctx, api.CreateProjectRequest{Name: "App"})
	require.NoError(t, err)
	member, _ := e.invite(root, "member@example.com", "Member", grant("app", api.Viewer))

	wrong, err := root.ChangeEmailWithResponse(ctx, api.ChangeEmailRequest{Email: "new@example.com", CurrentPassword: "nope"})
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, wrong.StatusCode())
	require.Equal(t, "current password is incorrect", errMsg(wrong.Body))

	taken, err := root.ChangeEmailWithResponse(ctx, api.ChangeEmailRequest{
		Email: "MEMBER@example.com", CurrentPassword: "super-secret-password",
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, taken.StatusCode(), "emails are unique regardless of case")

	ok, err := root.ChangeEmailWithResponse(ctx, api.ChangeEmailRequest{
		Email: "New@Example.com", CurrentPassword: "super-secret-password",
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, ok.StatusCode(), string(ok.Body))
	require.Equal(t, "new@example.com", ok.JSON200.Email)

	login, err := e.client("").LoginWithResponse(ctx, api.LoginRequest{Email: "new@example.com", Password: "super-secret-password", Client: &cli})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, login.StatusCode())

	again, err := member.ChangeEmailWithResponse(ctx, api.ChangeEmailRequest{
		Email: "new@example.com", CurrentPassword: "member-password-123",
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, again.StatusCode())
}

func TestChangePasswordSignsOutOtherSessions(t *testing.T) {
	e := newEnv(t)
	root, _ := e.setup()
	ctx := context.Background()
	login := func(pw string) *api.LoginResponse {
		r, err := e.client("").LoginWithResponse(ctx, api.LoginRequest{Email: "root@example.com", Password: pw, Client: &cli})
		require.NoError(t, err)
		return r
	}
	other := e.client(*login("super-secret-password").JSON200.Token)

	wrong, err := root.ChangePasswordWithResponse(ctx, api.ChangePasswordRequest{CurrentPassword: "nope", NewPassword: "brand-new-password-1"})
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, wrong.StatusCode())
	require.Equal(t, "current password is incorrect", errMsg(wrong.Body))

	short, err := root.ChangePasswordWithResponse(ctx, api.ChangePasswordRequest{CurrentPassword: "super-secret-password", NewPassword: "short"})
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, short.StatusCode())

	ok, err := root.ChangePasswordWithResponse(ctx, api.ChangePasswordRequest{
		CurrentPassword: "super-secret-password", NewPassword: "brand-new-password-1",
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, ok.StatusCode(), string(ok.Body))

	cur, err := root.GetMeWithResponse(ctx)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, cur.StatusCode(), "the current session stays signed in")
	old, err := other.GetMeWithResponse(ctx)
	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, old.StatusCode(), "other sessions are revoked")

	require.Equal(t, http.StatusUnauthorized, login("super-secret-password").StatusCode())
	require.Equal(t, http.StatusOK, login("brand-new-password-1").StatusCode())
}
