// Command sealr is the Sealr command-line client.
package main

import (
	"fmt"
	"os"

	"github.com/moin84/sealr/cli/internal/commands"
	"github.com/moin84/sealr/cli/internal/ui"
)

var version = "dev"

func main() {
	if err := commands.Root(version).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, ui.Err.Render("Error: ")+err.Error())
		os.Exit(1)
	}
}
