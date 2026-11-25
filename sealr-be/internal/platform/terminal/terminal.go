// Package terminal handles user interaction: prompts, hidden input and
// confirmations. Prompts go to the output writer (stderr in production) so
// that stdout stays clean for machine-readable output.
package terminal

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"

	"golang.org/x/term"
)

// ErrNotInteractive is returned when input is needed but stdin is not a terminal.
var ErrNotInteractive = errors.New("input required but stdin is not a terminal")

// Terminal reads from in and writes prompts to out.
type Terminal struct {
	in  *bufio.Reader
	out io.Writer
	fd  int
	tty bool
}

// New returns a Terminal. Hidden input is only available when in is a TTY.
func New(in io.Reader, out io.Writer) *Terminal {
	t := &Terminal{in: bufio.NewReader(in), out: out, fd: -1}
	if f, ok := in.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		t.fd, t.tty = int(f.Fd()), true
	}
	return t
}

// Interactive reports whether input comes from a terminal.
func (t *Terminal) Interactive() bool { return t.tty }

// Printf writes formatted output.
func (t *Terminal) Printf(format string, args ...any) { fmt.Fprintf(t.out, format, args...) }

// Println writes a line of output.
func (t *Terminal) Println(args ...any) { fmt.Fprintln(t.out, args...) }

// Prompt shows label and reads one visible line.
func (t *Terminal) Prompt(label string) (string, error) {
	if !t.tty {
		return "", ErrNotInteractive
	}
	fmt.Fprint(t.out, label)
	line, err := t.ReadLine()
	return string(line), err
}

// ReadLine reads one line without prompting, for piped input such as
// --password-stdin. The trailing newline is removed.
func (t *Terminal) ReadLine() ([]byte, error) {
	line, err := t.in.ReadBytes('\n')
	if err != nil && !(errors.Is(err, io.EOF) && len(line) > 0) {
		if errors.Is(err, io.EOF) {
			return nil, errors.New("unexpected end of input")
		}
		return nil, err
	}
	return bytes.TrimRight(line, "\r\n"), nil
}

// PromptSecret shows label and reads a line without echoing it.
func (t *Terminal) PromptSecret(label string) ([]byte, error) {
	if !t.tty {
		return nil, ErrNotInteractive
	}
	fmt.Fprint(t.out, label)
	state, err := term.GetState(t.fd)
	if err != nil {
		return nil, err
	}
	setSaved(t.fd, state)
	b, err := term.ReadPassword(t.fd)
	setSaved(-1, nil)
	fmt.Fprintln(t.out)
	return b, err
}

// Confirm asks a yes/no question. Anything except y/yes means no.
func (t *Terminal) Confirm(label string) (bool, error) {
	ans, err := t.Prompt(label + " [y/N]: ")
	if err != nil {
		return false, err
	}
	switch strings.ToLower(strings.TrimSpace(ans)) {
	case "y", "yes":
		return true, nil
	}
	return false, nil
}

var (
	savedMu    sync.Mutex
	savedFD    = -1
	savedState *term.State
)

func setSaved(fd int, st *term.State) {
	savedMu.Lock()
	defer savedMu.Unlock()
	savedFD, savedState = fd, st
}

// Restore re-enables echo if a hidden read was interrupted (e.g. by Ctrl-C).
func Restore() {
	savedMu.Lock()
	defer savedMu.Unlock()
	if savedState != nil {
		_ = term.Restore(savedFD, savedState)
		savedFD, savedState = -1, nil
	}
}
