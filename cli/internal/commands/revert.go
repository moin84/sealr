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

const revertSearchDepth = 200

func revertCmd() *cobra.Command {
	var ff fileFlags
	var yes bool
	cmd := &cobra.Command{
		Use:   "revert <commit>",
		Short: "Undo a change by creating a new commit that restores the previous values",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, t, err := ff.resolve(cmd.Context())
			if err != nil {
				return err
			}
			match, err := findCommit(cmd, c, t, strings.ToLower(args[0]))
			if err != nil {
				return err
			}
			fmt.Printf("Reverting %s %s %s\n", ui.Warn.Render(ui.ShortHash(match.Hash)), ui.Title.Render(match.Message), ui.Dim.Render("by "+match.Author.Name))
			if err := ui.Confirm("Revert this change?", yes); err != nil {
				return err
			}
			resp, err := c.RevertCommitWithResponse(cmd.Context(), t.Project, t.Folder, t.File, match.Id)
			if err := client.Check(resp, err, http.StatusOK); err != nil {
				return err
			}
			printCommit(resp.JSON200)
			return nil
		},
	}
	ff.register(cmd)
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return cmd
}

// findCommit matches a hash prefix or full commit id among recent commits.
func findCommit(cmd *cobra.Command, c *client.Client, t client.Target, ref string) (*api.CommitSummary, error) {
	limit := revertSearchDepth
	resp, err := c.ListCommitsWithResponse(cmd.Context(), t.Project, t.Folder, t.File, &api.ListCommitsParams{Limit: &limit})
	if err := client.Check(resp, err, http.StatusOK); err != nil {
		return nil, err
	}
	var match *api.CommitSummary
	for i, cm := range resp.JSON200.Commits {
		if strings.HasPrefix(cm.Hash, ref) || cm.Id.String() == ref {
			if match != nil {
				return nil, fmt.Errorf("%q matches more than one commit; use a longer prefix", ref)
			}
			match = &resp.JSON200.Commits[i]
		}
	}
	if match == nil {
		return nil, fmt.Errorf("no commit matching %q in the last %d commits of %s", ref, limit, t)
	}
	return match, nil
}
