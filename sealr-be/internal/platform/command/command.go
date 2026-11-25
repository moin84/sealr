package command

import (
	"context"
	"errors"
	"flag"
)

// ErrUsage marks an invalid invocation. The process exits with code 2.
var ErrUsage = errors.New("usage error")

// Command is one subcommand, such as "superadmin".
type Command struct {
	Name    string
	Summary string // one line, shown in the command list
	Usage   string // shown by "<program> <name> -h" above the flags

	// NeedsDatabase runs the router's database hook (migrations) before Run.
	NeedsDatabase bool

	// Flags registers the command's flags. It may be nil.
	Flags func(fs *flag.FlagSet)

	// Run executes the command after its flags have been parsed.
	Run func(ctx context.Context) error
}
