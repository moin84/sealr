package command

import (
	"io"

	"sealr/internal/platform/terminal"
)

// IO bundles the process streams handed to commands.
type IO struct {
	Stdout   io.Writer // machine-readable output only
	Stderr   io.Writer // messages for humans
	Terminal *terminal.Terminal
}
