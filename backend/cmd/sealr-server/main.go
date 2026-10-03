// Command sealr-server runs the Sealr API and web app.
//
//	sealr-server migrate up          apply schema migrations (always manual)
//	sealr-server serve               start the server
//	sealr-server gen-key             print a new random master key
//	sealr-server rotate-master-key   re-wrap project keys under a new master key
package main

import (
	"fmt"
	"os"

	"github.com/awnumar/memguard"
	"github.com/spf13/cobra"
)

var version = "dev"

func main() {
	root := &cobra.Command{
		Use:           "sealr-server",
		Short:         "Sealr self-hosted secret manager server",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(serveCmd(), migrateCmd(), genKeyCmd(), rotateCmd())
	err := root.Execute()
	memguard.Purge() // wipe all guarded key material before exiting
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
