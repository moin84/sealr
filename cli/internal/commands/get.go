package commands

import (
	"errors"
	"fmt"
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/spf13/cobra"

	"github.com/moin84/sealr/cli/internal/api"
	"github.com/moin84/sealr/cli/internal/client"
	"github.com/moin84/sealr/cli/internal/envfile"
	"github.com/moin84/sealr/cli/internal/securefile"
	"github.com/moin84/sealr/cli/internal/ui"
)

func getCmd() *cobra.Command {
	var ff fileFlags
	var key, out string
	cmd := &cobra.Command{
		Use:   "get",
		Short: "Show secrets, one key, or write them to a file",
		Example: `  sealr get -p billing-api -e prod                 # all keys and values
  sealr get -p billing-api -e prod -k API_KEY      # one value (raw, pipe-friendly)
  sealr get -p billing-api -e prod -f .env         # overwrite .env with the cloud copy`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if key != "" && out != "" {
				return errors.New("use either -k or -f, not both")
			}
			c, t, err := ff.resolve(cmd.Context())
			if err != nil {
				return err
			}
			list, err := c.ListSecrets(cmd.Context(), t)
			if err != nil {
				return err
			}
			switch {
			case key != "":
				return printValue(list, t, key)
			case out != "":
				return writeEnvFile(list, t, out)
			default:
				printAll(list, t)
				return nil
			}
		},
	}
	ff.register(cmd)
	cmd.Flags().StringVarP(&key, "key", "k", "", "print only this key's value")
	cmd.Flags().StringVarP(&out, "file", "f", "", "write all secrets to this file, replacing its contents")
	return cmd
}

func printValue(list *api.SecretList, t client.Target, key string) error {
	for _, s := range list.Secrets {
		if s.Key == key {
			fmt.Println(s.Value)
			return nil
		}
	}
	return fmt.Errorf("key %q not found in %s", key, t)
}

// writeEnvFile atomically replaces path with owner-only permissions.
func writeEnvFile(list *api.SecretList, t client.Target, path string) error {
	pairs := toPairs(list.Secrets)
	if err := securefile.Write(path, []byte(envfile.Marshal(pairs))); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "%s Wrote %d secrets from %s to %s\n", ui.Check(), len(pairs), t, path)
	return nil
}

// printAll shows a table on a terminal and plain dotenv when piped.
func printAll(list *api.SecretList, t client.Target) {
	if len(list.Secrets) == 0 {
		fmt.Fprintf(os.Stderr, "%s is empty.\n", t)
		return
	}
	if !ui.StdoutIsTTY() {
		fmt.Print(envfile.Marshal(toPairs(list.Secrets)))
		return
	}
	tb := table.New().Border(lipgloss.RoundedBorder()).BorderStyle(ui.Dim).Headers("KEY", "VALUE", "UPDATED")
	for _, s := range list.Secrets {
		tb.Row(ui.Key.Render(s.Key), s.Value, ui.Dim.Render(s.UpdatedBy.Name+", "+ui.Ago(s.UpdatedAt)))
	}
	fmt.Println(ui.Title.Render(t.String()))
	fmt.Println(tb)
}
