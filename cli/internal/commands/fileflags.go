package commands

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/moin84/sealr/cli/internal/client"
)

// fileFlags are shared by every command that addresses one env file.
type fileFlags struct {
	project, env, name string
}

func (f *fileFlags) register(cmd *cobra.Command) {
	cmd.Flags().StringVarP(&f.project, "project", "p", "", "project slug (required)")
	cmd.Flags().StringVarP(&f.env, "env", "e", "", "environment folder, e.g. prod, staging, dev (required)")
	cmd.Flags().StringVarP(&f.name, "name", "n", "", "file inside the environment, e.g. .env.backend (optional if there is only one)")
	_ = cmd.MarkFlagRequired("project")
	_ = cmd.MarkFlagRequired("env")
}

// resolve logs in and resolves the targeted file.
func (f *fileFlags) resolve(ctx context.Context) (*client.Client, client.Target, error) {
	c, err := loggedIn()
	if err != nil {
		return nil, client.Target{}, err
	}
	t, err := c.ResolveFile(ctx, f.project, f.env, f.name)
	return c, t, err
}
