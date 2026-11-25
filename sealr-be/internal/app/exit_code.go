package app

import (
	"errors"
	"fmt"

	"sealr/internal/platform/command"
	"sealr/internal/platform/config"
	"sealr/internal/platform/database"
)

// Process exit codes.
const (
	ExitOK    = 0
	ExitError = 1
	ExitUsage = 2
)

// exitCode reports err to the user and returns the matching exit code.
func exitCode(err error, stdio command.IO) int {
	switch {
	case err == nil:
		return ExitOK
	case errors.Is(err, database.ErrNotConfigured):
		fmt.Fprintf(stdio.Stderr, "error: %v: set %s, %s and %s (or %s)\n",
			err, config.EnvDBHost, config.EnvDBUser, config.EnvDBName, config.EnvDatabaseURL)
		return ExitError
	case errors.Is(err, command.ErrUsage):
		if msg := err.Error(); msg != command.ErrUsage.Error() {
			fmt.Fprintln(stdio.Stderr, "error:", msg)
		}
		return ExitUsage
	default:
		fmt.Fprintln(stdio.Stderr, "error:", err)
		return ExitError
	}
}
