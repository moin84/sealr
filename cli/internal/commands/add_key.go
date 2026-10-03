package commands

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/moin84/sealr/cli/internal/api"
	"github.com/moin84/sealr/cli/internal/client"
	"github.com/moin84/sealr/cli/internal/ui"
)

const maxValueBytes = 64 << 10

// addKey sets one key. If it already exists, the current and new values are
// shown and the update must be confirmed.
func addKey(cmd *cobra.Command, o addOptions) error {
	c, t, err := o.ff.resolve(cmd.Context())
	if err != nil {
		return err
	}
	list, err := c.ListSecrets(cmd.Context(), t)
	if err != nil {
		return err
	}
	value, err := readValue(cmd, o.key, o.value)
	if err != nil {
		return err
	}
	if proceed, err := confirmOverwrite(list, t, o.key, value, o.yes); err != nil || !proceed {
		return err
	}
	resp, err := c.CreateCommitWithResponse(cmd.Context(), t.Project, t.Folder, t.File, api.CreateCommitRequest{
		BaseCommitId: list.HeadCommitId, Message: o.messagePtr(),
		Changes: []api.Change{{Key: o.key, Op: api.Set, Value: &value}},
	})
	if err := client.Check(resp, err, http.StatusOK); err != nil {
		return err
	}
	printCommit(resp.JSON200)
	return nil
}

func confirmOverwrite(list *api.SecretList, t client.Target, key, value string, yes bool) (bool, error) {
	for _, s := range list.Secrets {
		if s.Key != key {
			continue
		}
		if s.Value == value {
			fmt.Printf("%s already has that value; nothing to do.\n", ui.Key.Render(key))
			return false, nil
		}
		fmt.Printf("%s already exists in %s\n", ui.Key.Render(key), t)
		fmt.Printf("  %s %s\n  %s %s\n", ui.Del.Render("- current:"), s.Value, ui.Add.Render("+ new:    "), value)
		return true, ui.Confirm(fmt.Sprintf("Update %s?", key), yes)
	}
	fmt.Printf("Adding new key %s to %s\n", ui.Key.Render(key), t)
	return true, nil
}

// readValue resolves -v: a literal, "-" for stdin, or a hidden prompt (so the
// value never lands in shell history).
func readValue(cmd *cobra.Command, key, value string) (string, error) {
	switch {
	case value == "-":
		b, err := io.ReadAll(io.LimitReader(os.Stdin, maxValueBytes+1))
		if err != nil {
			return "", err
		}
		if len(b) > maxValueBytes {
			return "", fmt.Errorf("value is larger than %d bytes", maxValueBytes)
		}
		return strings.TrimSuffix(strings.TrimSuffix(string(b), "\n"), "\r"), nil
	case cmd.Flags().Changed("value"):
		return value, nil
	default:
		return ui.Prompt("Value for "+key, "", true, nil)
	}
}
