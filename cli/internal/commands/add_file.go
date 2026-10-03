package commands

import (
	"fmt"
	"net/http"
	"os"

	"github.com/spf13/cobra"

	"github.com/moin84/sealr/cli/internal/api"
	"github.com/moin84/sealr/cli/internal/client"
	"github.com/moin84/sealr/cli/internal/envfile"
	"github.com/moin84/sealr/cli/internal/ui"
)

// pushFile replaces the cloud copy with a local .env file after showing the
// added (+), changed (~) and removed (-) keys and asking for confirmation.
func pushFile(cmd *cobra.Command, o addOptions) error {
	pairs, err := readEnvFile(o.in)
	if err != nil {
		return err
	}
	c, t, err := o.ff.resolve(cmd.Context())
	if err != nil {
		return err
	}
	list, err := c.ListSecrets(cmd.Context(), t)
	if err != nil {
		return err
	}
	d := envfile.Diff(toPairs(list.Secrets), pairs)
	if d.Empty() {
		fmt.Printf("%s already matches %s; nothing to push.\n", t, o.in)
		return nil
	}
	fmt.Printf("Pushing %s to %s replaces the cloud copy:\n", o.in, ui.Title.Render(t.String()))
	ui.PrintKeys(ui.Add, "+", d.Added)
	ui.PrintKeys(ui.Warn, "~", d.Updated)
	ui.PrintKeys(ui.Del, "-", d.Removed)
	question := fmt.Sprintf("Push %d keys (+%d ~%d -%d)?", len(pairs), len(d.Added), len(d.Updated), len(d.Removed))
	if err := ui.Confirm(question, o.yes); err != nil {
		return err
	}
	kvs := make([]api.KeyValue, len(pairs))
	for i, p := range pairs {
		kvs[i] = api.KeyValue{Key: p.Key, Value: p.Value}
	}
	resp, err := c.ReplaceSecretsWithResponse(cmd.Context(), t.Project, t.Folder, t.File, api.ReplaceSecretsRequest{
		BaseCommitId: list.HeadCommitId, Message: o.messagePtr(), Secrets: kvs,
	})
	if err := client.Check(resp, err, http.StatusOK); err != nil {
		return err
	}
	printCommit(resp.JSON200)
	return nil
}

func readEnvFile(path string) ([]envfile.Pair, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	pairs, err := envfile.Parse(string(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return pairs, nil
}
