package commands

import (
	"errors"

	"github.com/spf13/cobra"
)

type addOptions struct {
	ff                      fileFlags
	key, value, in, message string
	yes                     bool
}

func addCmd() *cobra.Command {
	var o addOptions
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Set one key, or replace the whole file from a local .env",
		Example: `  sealr add -p billing-api -e prod -k API_KEY -v sk_live_123
  echo -n "$TOKEN" | sealr add -p billing-api -e prod -k API_KEY -v -   # value from stdin
  sealr add -p billing-api -e prod -f .env                             # replace the cloud copy`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			switch {
			case o.key != "" && o.in != "":
				return errors.New("use either -k or -f, not both")
			case o.key != "":
				return addKey(cmd, o)
			case o.in != "":
				return pushFile(cmd, o)
			default:
				return errors.New("pass -k KEY -v VALUE to set one key, or -f FILE to push a file")
			}
		},
	}
	o.ff.register(cmd)
	cmd.Flags().StringVarP(&o.key, "key", "k", "", "key to set")
	cmd.Flags().StringVarP(&o.value, "value", "v", "", `value to set ("-" reads stdin; omit to be prompted)`)
	cmd.Flags().StringVarP(&o.in, "file", "f", "", "local .env file to push (replaces the cloud copy)")
	cmd.Flags().StringVarP(&o.message, "message", "m", "", "describe the change (shown in history)")
	cmd.Flags().BoolVarP(&o.yes, "yes", "y", false, "skip the confirmation prompt")
	return cmd
}

func (o addOptions) messagePtr() *string {
	if o.message == "" {
		return nil
	}
	return &o.message
}
