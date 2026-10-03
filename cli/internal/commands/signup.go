package commands

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/spf13/cobra"

	"github.com/moin84/sealr/cli/internal/api"
	"github.com/moin84/sealr/cli/internal/client"
	"github.com/moin84/sealr/cli/internal/ui"
)

const maxSetupCodeAttempts = 3

func signupCmd() *cobra.Command {
	var server string
	cmd := &cobra.Command{
		Use:   "signup",
		Short: "Create your account with an invitation code (or set up a new instance)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := anonymous(server)
			if err != nil {
				return err
			}
			st, err := c.GetStatusWithResponse(cmd.Context())
			if err := client.Check(st, err, http.StatusOK); err != nil {
				return err
			}
			if !st.JSON200.Initialized {
				return superAdminSignup(cmd.Context(), c)
			}
			return invitationSignup(cmd.Context(), c)
		},
	}
	cmd.Flags().StringVar(&server, "server", "", "Sealr server URL, e.g. https://sealr.example.com")
	return cmd
}

// superAdminSignup runs the one-time instance setup: code, email and
// password, then the organization name.
func superAdminSignup(ctx context.Context, c *client.Client) error {
	fmt.Println(ui.Title.Render("This Sealr instance is not set up yet."))
	fmt.Println("Enter the super admin code from the server's SEALR_SUPER_ADMIN_CODE.")
	code, err := promptSetupCode(ctx, c)
	if err != nil {
		return err
	}
	email, err := ui.Prompt("Email", "", false, ui.Required("email"))
	if err != nil {
		return err
	}
	password, err := ui.NewPassword()
	if err != nil {
		return err
	}
	org, err := ui.Prompt("Organization name", "", false, ui.Required("organization name"))
	if err != nil {
		return err
	}
	resp, err := c.SetupWithResponse(ctx, api.SetupRequest{
		Code: code, Email: api.Email(strings.TrimSpace(email)), Password: password,
		OrganizationName: org, Client: &cliClient,
	})
	if err := client.Check(resp, err, http.StatusCreated); err != nil {
		return err
	}
	fmt.Printf("%s Organization %s created. You are the super admin.\n", ui.Check(), ui.Title.Render(org))
	return saveLogin(c, resp.JSON201)
}

func promptSetupCode(ctx context.Context, c *client.Client) (string, error) {
	for attempt := 1; ; attempt++ {
		code, err := ui.Prompt("Super admin code", "", true, ui.Required("code"))
		if err != nil {
			return "", err
		}
		resp, err := c.VerifySetupCodeWithResponse(ctx, api.SetupVerifyRequest{Code: code})
		err = client.Check(resp, err, http.StatusNoContent)
		if err == nil {
			return code, nil
		}
		if attempt == maxSetupCodeAttempts || resp == nil || resp.StatusCode() != http.StatusUnauthorized {
			return "", err
		}
		fmt.Println(ui.Err.Render(err.Error()))
	}
}

// invitationSignup creates an account from an invitation code. The email
// comes from the invitation; only a name and password are asked.
func invitationSignup(ctx context.Context, c *client.Client) error {
	code, err := ui.Prompt("Invitation code", "", false, ui.Required("invitation code"))
	if err != nil {
		return err
	}
	code = strings.TrimSpace(code)
	look, err := c.LookupInvitationWithResponse(ctx, api.InvitationCodeRequest{Code: code})
	if err := client.Check(look, err, http.StatusOK); err != nil {
		return err
	}
	fmt.Printf("Invitation for %s\n", ui.Title.Render(look.JSON200.Email))
	for _, g := range look.JSON200.Grants {
		fmt.Printf("  • %s %s\n", g.ProjectName, ui.Dim.Render("("+string(g.Role)+")"))
	}
	name, err := ui.Prompt("Your name", "", false, ui.Required("name"))
	if err != nil {
		return err
	}
	password, err := ui.NewPassword()
	if err != nil {
		return err
	}
	resp, err := c.AcceptInvitationWithResponse(ctx, api.AcceptInvitationRequest{
		Code: code, Name: strings.TrimSpace(name), Password: password, Client: &cliClient,
	})
	if err := client.Check(resp, err, http.StatusCreated); err != nil {
		return err
	}
	return saveLogin(c, resp.JSON201)
}
