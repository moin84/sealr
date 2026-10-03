package httpapi_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/moin84/sealr/backend/api"
)

func TestInvitationGrantsRolesAcrossProjects(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	root, _ := e.setup()
	for _, n := range []string{"Billing API", "Web App", "Secret Project"} {
		r, err := root.CreateProjectWithResponse(ctx, api.CreateProjectRequest{Name: n})
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, r.StatusCode(), string(r.Body))
	}
	dup, _ := root.CreateProjectWithResponse(ctx, api.CreateProjectRequest{Name: "billing api"})
	require.Equal(t, "billing-api-2", dup.JSON201.Slug)

	alice, _ := e.invite(root, "alice@example.com", "Alice", grant("billing-api", api.Admin), grant("web-app", api.Viewer))
	ps, err := alice.ListProjectsWithResponse(ctx)
	require.NoError(t, err)
	roles := map[string]api.Role{}
	for _, p := range ps.JSON200.Projects {
		roles[p.Slug] = p.Role
	}
	require.Equal(t, map[string]api.Role{"billing-api": api.Admin, "web-app": api.Viewer}, roles)

	hidden, _ := alice.GetProjectWithResponse(ctx, "secret-project")
	require.Equal(t, http.StatusNotFound, hidden.StatusCode(), "non-members must not learn a project exists")
}

func TestProjectAdminScope(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	root, _ := e.setup()
	root.CreateProjectWithResponse(ctx, api.CreateProjectRequest{Name: "Billing API"})
	root.CreateProjectWithResponse(ctx, api.CreateProjectRequest{Name: "Web App"})
	alice, aliceUser := e.invite(root, "alice@example.com", "Alice", grant("billing-api", api.Admin), grant("web-app", api.Viewer))

	ok, _ := alice.CreateFolderWithResponse(ctx, "billing-api", api.CreateFolderRequest{Name: "prod"})
	require.Equal(t, http.StatusCreated, ok.StatusCode())
	no, _ := alice.CreateFolderWithResponse(ctx, "web-app", api.CreateFolderRequest{Name: "prod"})
	require.Equal(t, http.StatusForbidden, no.StatusCode())
	noProj, _ := alice.CreateProjectWithResponse(ctx, api.CreateProjectRequest{Name: "Mine"})
	require.Equal(t, http.StatusForbidden, noProj.StatusCode())

	bad, _ := alice.CreateInvitationWithResponse(ctx, api.CreateInvitationRequest{
		Email: "bob@example.com", Grants: &[]api.InvitationGrant{grant("web-app", api.Viewer)}})
	require.Equal(t, http.StatusForbidden, bad.StatusCode(), "admins invite only into projects they administer")
	none, _ := alice.CreateInvitationWithResponse(ctx, api.CreateInvitationRequest{Email: "bob@example.com"})
	require.Equal(t, http.StatusBadRequest, none.StatusCode())

	bob, bobUser := e.invite(alice, "bob@example.com", "Bob", grant("billing-api", api.Editor))
	f, _ := bob.CreateFileWithResponse(ctx, "billing-api", "prod", api.CreateFileRequest{Name: ".env"})
	require.Equal(t, http.StatusForbidden, f.StatusCode(), "editors cannot create files")

	demote, _ := alice.UpdateMemberWithResponse(ctx, "billing-api", aliceUser.Id, api.UpdateMemberRequest{Role: api.Editor})
	require.Equal(t, http.StatusConflict, demote.StatusCode(), "last admin cannot be demoted")
	promote, _ := alice.UpdateMemberWithResponse(ctx, "billing-api", bobUser.Id, api.UpdateMemberRequest{Role: api.Admin})
	require.Equal(t, http.StatusOK, promote.StatusCode())
	demote, _ = alice.UpdateMemberWithResponse(ctx, "billing-api", aliceUser.Id, api.UpdateMemberRequest{Role: api.Editor})
	require.Equal(t, http.StatusOK, demote.StatusCode())
}

func TestInvitationCodesAreSingleUse(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	root, _ := e.setup()
	inv, _ := root.CreateInvitationWithResponse(ctx, api.CreateInvitationRequest{Email: "carol@example.com"})
	code := inv.JSON201.Code

	look, _ := e.client("").LookupInvitationWithResponse(ctx, api.InvitationCodeRequest{Code: code})
	require.Equal(t, "carol@example.com", look.JSON200.Email)
	first, _ := e.client("").AcceptInvitationWithResponse(ctx, api.AcceptInvitationRequest{Code: code, Name: "Carol", Password: "carol-password-1"})
	require.Equal(t, http.StatusCreated, first.StatusCode())
	second, _ := e.client("").AcceptInvitationWithResponse(ctx, api.AcceptInvitationRequest{Code: code, Name: "Mallory", Password: "mallory-password"})
	require.Equal(t, http.StatusNotFound, second.StatusCode())

	exists, _ := root.CreateInvitationWithResponse(ctx, api.CreateInvitationRequest{Email: "CAROL@example.com"})
	require.Equal(t, http.StatusConflict, exists.StatusCode())
}

func TestLogoutRevokesToken(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	root, _ := e.setup()
	out, _ := root.LogoutWithResponse(ctx)
	require.Equal(t, http.StatusNoContent, out.StatusCode())
	after, _ := root.GetMeWithResponse(ctx)
	require.Equal(t, http.StatusUnauthorized, after.StatusCode())
}
