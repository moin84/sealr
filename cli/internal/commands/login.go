package commands

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/spf13/cobra"

	"github.com/moin84/sealr/cli/internal/api"
	"github.com/moin84/sealr/cli/internal/client"
	"github.com/moin84/sealr/cli/internal/config"
	"github.com/moin84/sealr/cli/internal/ui"
)

var cliClient = api.Cli

func loginCmd() *cobra.Command {
	var server string
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Log in with your email and password",
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := anonymous(server)
			if err != nil {
				return err
			}
			email, err := ui.Prompt("Email", c.Config.Email, false, ui.Required("email"))
			if err != nil {
				return err
			}
			password, err := ui.Prompt("Password", "", true, ui.Required("password"))
			if err != nil {
				return err
			}
			resp, err := c.LoginWithResponse(cmd.Context(), api.LoginRequest{
				Email: api.Email(strings.TrimSpace(email)), Password: password, Client: &cliClient,
			})
			if err := client.Check(resp, err, http.StatusOK); err != nil {
				return err
			}
			return saveLogin(c, resp.JSON200)
		},
	}
	cmd.Flags().StringVar(&server, "server", "", "Sealr server URL, e.g. https://sealr.example.com")
	return cmd
}

// saveLogin stores the token and server after a successful login or signup.
func saveLogin(c *client.Client, resp *api.AuthResponse) error {
	if resp.Token == nil {
		return fmt.Errorf("server did not return a CLI token")
	}
	where, err := config.SaveToken(c.Server, *resp.Token)
	if err != nil {
		return fmt.Errorf("saving token: %w", err)
	}
	c.Config.Server, c.Config.Email = c.Server, resp.User.Email
	if err := c.Config.Save(); err != nil {
		return err
	}
	fmt.Printf("%s Logged in to %s as %s %s\n", ui.Check(), c.Server, ui.Title.Render(resp.User.Name),
		ui.Dim.Render("(token stored in "+where+")"))
	return nil
}
