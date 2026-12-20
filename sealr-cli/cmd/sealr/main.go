package main

import (
	"fmt"
	"os"

	"sealr/cli"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "sealr:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return cli.Usage
	}
	switch args[0] {
	case "version":
		fmt.Println("sealr 0.1.0-dev")
		return nil
	default:
		return cli.Run(args)
	}
}
