package ui

import (
	"bufio"
	"os"
	"strings"

	"golang.org/x/term"
)

// Interactive reports whether stdin is a terminal.
func Interactive() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

// StdoutIsTTY reports whether stdout is a terminal (vs. a pipe or file).
func StdoutIsTTY() bool { return term.IsTerminal(int(os.Stdout.Fd())) }

var stdin = bufio.NewReader(os.Stdin)

func readLine() (string, error) {
	s, err := stdin.ReadString('\n')
	if err != nil && s == "" {
		return "", err
	}
	return strings.TrimRight(s, "\r\n"), nil
}
