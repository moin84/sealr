package ui

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/huh"
)

// ErrAborted is returned when the user cancels a prompt or confirmation.
var ErrAborted = errors.New("aborted")

const minPasswordLen = 12

// Prompt asks for one line of input. secret hides what is typed. Without a
// terminal it reads a plain line from stdin so commands can be scripted.
func Prompt(title, def string, secret bool, validate func(string) error) (string, error) {
	if !Interactive() {
		return promptPlain(title, def, validate)
	}
	v := def
	in := huh.NewInput().Title(title).Value(&v)
	if secret {
		in = in.EchoMode(huh.EchoModePassword)
	}
	if validate != nil {
		in = in.Validate(validate)
	}
	if err := in.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return "", ErrAborted
		}
		return "", err
	}
	shown := v
	if secret {
		shown = "********"
	}
	fmt.Fprintf(os.Stderr, "%s %s\n", Dim.Render(title+":"), shown)
	return v, nil
}

func promptPlain(title, def string, validate func(string) error) (string, error) {
	fmt.Fprintf(os.Stderr, "%s: ", title)
	v, err := readLine()
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", strings.ToLower(title), err)
	}
	if v == "" {
		v = def
	}
	if validate != nil {
		if err := validate(v); err != nil {
			return "", err
		}
	}
	return v, nil
}

// Required builds a validator rejecting blank input.
func Required(name string) func(string) error {
	return func(s string) error {
		if strings.TrimSpace(s) == "" {
			return fmt.Errorf("%s is required", name)
		}
		return nil
	}
}

// NewPassword asks for a password twice.
func NewPassword() (string, error) {
	pw, err := Prompt(fmt.Sprintf("Password (min %d characters)", minPasswordLen), "", true, func(s string) error {
		if len(s) < minPasswordLen {
			return fmt.Errorf("password must be at least %d characters", minPasswordLen)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	again, err := Prompt("Confirm password", "", true, nil)
	if err != nil {
		return "", err
	}
	if pw != again {
		return "", errors.New("passwords do not match")
	}
	return pw, nil
}
