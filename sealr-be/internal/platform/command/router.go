package command

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"
)

// Router dispatches arguments to registered Commands.
type Router struct {
	program  string
	version  string
	io       IO
	commands map[string]Command
	beforeDB func(ctx context.Context) error
}

// NewRouter returns an empty router.
func NewRouter(program, version string, stdio IO) *Router {
	return &Router{program: program, version: version, io: stdio, commands: map[string]Command{}}
}

// Register adds commands. An empty or duplicate name is a programming error.
func (r *Router) Register(cmds ...Command) {
	for _, c := range cmds {
		if c.Name == "" || c.Run == nil {
			panic("command: a command needs a Name and Run")
		}
		if _, dup := r.commands[c.Name]; dup {
			panic("command: duplicate command " + c.Name)
		}
		r.commands[c.Name] = c
	}
}

// BeforeDatabase sets a hook that runs before every command with
// NeedsDatabase, after its flags parse successfully.
func (r *Router) BeforeDatabase(fn func(ctx context.Context) error) { r.beforeDB = fn }

// Run executes the command named by args[0].
func (r *Router) Run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		r.printUsage(r.io.Stderr)
		return ErrUsage
	}
	switch args[0] {
	case "help", "-h", "--help":
		r.printUsage(r.io.Stdout)
		return nil
	case "version", "--version":
		fmt.Fprintln(r.io.Stdout, r.version)
		return nil
	}

	cmd, ok := r.commands[args[0]]
	if !ok {
		fmt.Fprintf(r.io.Stderr, "unknown command %q\n\n", args[0])
		r.printUsage(r.io.Stderr)
		return ErrUsage
	}
	if err := r.parseFlags(cmd, args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if cmd.NeedsDatabase && r.beforeDB != nil {
		if err := r.beforeDB(ctx); err != nil {
			return err
		}
	}
	return cmd.Run(ctx)
}

func (r *Router) parseFlags(cmd Command, args []string) error {
	fs := flag.NewFlagSet(cmd.Name, flag.ContinueOnError)
	fs.SetOutput(r.io.Stderr)
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: %s %s [flags]\n\n", r.program, cmd.Name)
		if cmd.Usage != "" {
			fmt.Fprintf(fs.Output(), "%s\n\n", strings.TrimSpace(cmd.Usage))
		}
		fs.PrintDefaults()
	}
	if cmd.Flags != nil {
		cmd.Flags(fs)
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return err
		}
		return fmt.Errorf("%w: %v", ErrUsage, err)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("%w: unexpected argument %q", ErrUsage, fs.Arg(0))
	}
	return nil
}

func (r *Router) printUsage(w io.Writer) {
	names := make([]string, 0, len(r.commands))
	for n := range r.commands {
		names = append(names, n)
	}
	sort.Strings(names)

	fmt.Fprintf(w, "Usage: %s <command> [flags]\n\nCommands:\n", r.program)
	for _, n := range names {
		fmt.Fprintf(w, "  %-12s %s\n", n, r.commands[n].Summary)
	}
	fmt.Fprintf(w, "  %-12s %s\n", "version", "Print the version")
	fmt.Fprintf(w, "\nRun \"%s <command> -h\" for a command's flags.\n", r.program)
}
