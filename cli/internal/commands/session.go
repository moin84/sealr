package commands

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"

	"github.com/moin84/sealr/cli/internal/client"
	"github.com/moin84/sealr/cli/internal/config"
	"github.com/moin84/sealr/cli/internal/ui"
)

func logoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Revoke this machine's session and remove the stored token",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			if cfg.Server == "" {
				fmt.Println("Not logged in.")
				return nil
			}
			server, err := config.NormalizeServer(cfg.Server)
			if err != nil {
				return err
			}
			// Revoke server side first; remove the local token regardless.
			if c, err := loggedIn(); err == nil {
				resp, err := c.LogoutWithResponse(cmd.Context())
				if client.Check(resp, err, http.StatusNoContent) != nil {
					fmt.Println(ui.Warn.Render("! Could not reach the server to revoke the session; removing it locally."))
				}
			}
			if err := config.DeleteToken(server); err != nil {
				return err
			}
			fmt.Printf("%s Logged out of %s\n", ui.Check(), server)
			return nil
		},
	}
}

func whoamiCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "Show the logged-in user",
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := loggedIn()
			if err != nil {
				return err
			}
			resp, err := c.GetMeWithResponse(cmd.Context())
			if err := client.Check(resp, err, http.StatusOK); err != nil {
				return err
			}
			u := resp.JSON200.User
			role := ""
			if u.IsSuperAdmin {
				role = ui.Warn.Render(" (super admin)")
			}
			fmt.Printf("%s <%s>%s\n%s %s\n%s %s\n", ui.Title.Render(u.Name), u.Email, role,
				ui.Dim.Render("organization:"), resp.JSON200.OrganizationName, ui.Dim.Render("server:"), c.Server)
			return nil
		},
	}
}
