// Package commands defines the sealr CLI commands.
package commands

import (
	"github.com/spf13/cobra"

	"github.com/moin84/sealr/cli/internal/client"
)

var userAgent = "sealr-cli/dev"

// Root returns the top-level command.
func Root(version string) *cobra.Command {
	userAgent = "sealr-cli/" + version
	root := &cobra.Command{
		Use:           "sealr",
		Short:         "Sealr: self-hosted secrets for developers",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(
		loginCmd(), signupCmd(), logoutCmd(), whoamiCmd(),
		projectsCmd(), getCmd(), addCmd(), logCmd(), revertCmd(),
	)
	return root
}

// loggedIn returns a client for the configured server with the stored token.
func loggedIn() (*client.Client, error) { return client.New("", userAgent, true) }

// anonymous returns a client without a token, for login and signup.
func anonymous(server string) (*client.Client, error) { return client.New(server, userAgent, false) }
