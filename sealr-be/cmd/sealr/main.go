// Command sealr is the Sealr backend binary.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"sealr/internal/app"
	"sealr/internal/platform/command"
	"sealr/internal/platform/config"
	"sealr/internal/platform/terminal"
)

// version is set at build time: -ldflags "-X main.version=1.2.3".
var version = "dev"

func main() {
	// Prompts block in a read that context cancellation cannot interrupt, so
	// on Ctrl-C restore the terminal and exit. Postgres rolls back any open
	// transaction when the connection drops.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sig
		terminal.Restore()
		fmt.Fprintln(os.Stderr, "\ninterrupted")
		os.Exit(130)
	}()

	cfg, err := config.FromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(app.ExitError)
	}
	stdio := command.IO{
		Stdout:   os.Stdout,
		Stderr:   os.Stderr,
		Terminal: terminal.New(os.Stdin, os.Stderr),
	}
	os.Exit(app.Run(context.Background(), os.Args[1:], version, cfg, stdio))
}
