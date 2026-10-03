package commands

import (
	"fmt"
	"net/http"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/spf13/cobra"

	"github.com/moin84/sealr/cli/internal/client"
)

func projectsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "projects",
		Short: "List the projects you can access",
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := loggedIn()
			if err != nil {
				return err
			}
			resp, err := c.ListProjectsWithResponse(cmd.Context())
			if err := client.Check(resp, err, http.StatusOK); err != nil {
				return err
			}
			if len(resp.JSON200.Projects) == 0 {
				fmt.Println("You are not a member of any project yet.")
				return nil
			}
			t := table.New().Border(lipgloss.HiddenBorder()).Headers("SLUG", "NAME", "ROLE")
			for _, p := range resp.JSON200.Projects {
				t.Row(p.Slug, p.Name, string(p.Role))
			}
			fmt.Println(t)
			return nil
		},
	}
}
