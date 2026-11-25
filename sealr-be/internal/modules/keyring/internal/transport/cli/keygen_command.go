// Package cli exposes keyring use cases as CLI commands.
package cli

import (
	"context"
	"flag"
	"fmt"

	"sealr/internal/modules/keyring/internal/domain"
	"sealr/internal/platform/command"
)

// KeyGenerator is the part of the keyring service keygen needs.
type KeyGenerator interface {
	GenerateMasterKey() (domain.MasterKey, error)
	GenerateMasterKeyFile(path string) error
}

// KeygenCommand generates a new master key.
func KeygenCommand(gen KeyGenerator, stdio command.IO) command.Command {
	var out string
	return command.Command{
		Name:    "keygen",
		Summary: "Generate a new master key file",
		Usage: `Writes a new random 256-bit master key to --out with mode 0600.
Copy it somewhere safe and offline: it cannot be recovered.`,
		Flags: func(fs *flag.FlagSet) {
			fs.StringVar(&out, "out", "", "file to write (must not exist), or - for stdout")
		},
		Run: func(context.Context) error {
			switch out {
			case "":
				return fmt.Errorf("%w: --out is required", command.ErrUsage)
			case "-":
				mk, err := gen.GenerateMasterKey()
				if err != nil {
					return err
				}
				defer mk.Destroy()
				fmt.Fprintln(stdio.Stdout, mk.Encode())
				return nil
			}
			if err := gen.GenerateMasterKeyFile(out); err != nil {
				return fmt.Errorf("write master key: %w", err)
			}
			fmt.Fprintf(stdio.Stderr, "Wrote master key to %s\n", out)
			fmt.Fprintln(stdio.Stderr, "Copy it somewhere safe and offline now. It cannot be recovered, and `sealr superadmin` deletes this file.")
			return nil
		},
	}
}
