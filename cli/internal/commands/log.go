package commands

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/spf13/cobra"

	"github.com/moin84/sealr/cli/internal/api"
	"github.com/moin84/sealr/cli/internal/client"
	"github.com/moin84/sealr/cli/internal/ui"
)

func logCmd() *cobra.Command {
	var ff fileFlags
	var limit int
	cmd := &cobra.Command{
		Use:   "log",
		Short: "Show the change history of a file (who changed what, when)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, t, err := ff.resolve(cmd.Context())
			if err != nil {
				return err
			}
			resp, err := c.ListCommitsWithResponse(cmd.Context(), t.Project, t.Folder, t.File, &api.ListCommitsParams{Limit: &limit})
			if err := client.Check(resp, err, http.StatusOK); err != nil {
				return err
			}
			if len(resp.JSON200.Commits) == 0 {
				fmt.Printf("%s has no history yet.\n", t)
				return nil
			}
			for _, cm := range resp.JSON200.Commits {
				printLogEntry(cm)
			}
			return nil
		},
	}
	ff.register(cmd)
	cmd.Flags().IntVar(&limit, "limit", 20, "number of commits to show (max 200)")
	return cmd
}

func printLogEntry(c api.CommitSummary) {
	fmt.Printf("%s %s\n", ui.Warn.Render(ui.ShortHash(c.Hash)), ui.Title.Render(c.Message))
	fmt.Printf("    %s\n", ui.Dim.Render(c.Author.Name+" · "+c.CreatedAt.Local().Format("2006-01-02 15:04:05")))
	parts := make([]string, len(c.Changes))
	for i, ch := range c.Changes {
		if ch.Op == api.Delete {
			parts[i] = ui.Del.Render("-" + ch.Key)
		} else {
			parts[i] = ui.Add.Render("~" + ch.Key)
		}
	}
	fmt.Printf("    %s\n", strings.Join(parts, " "))
}
