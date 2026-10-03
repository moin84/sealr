package ui

import (
	"errors"

	"github.com/charmbracelet/huh"
)

// Confirm asks a yes/no question; yes skips it. Without a terminal it
// refuses, so destructive commands in scripts must pass --yes explicitly.
func Confirm(question string, yes bool) error {
	if yes {
		return nil
	}
	if !Interactive() {
		return errors.New("confirmation required; re-run with --yes to proceed non-interactively")
	}
	ok := false
	err := huh.NewConfirm().Title(question).Affirmative("Yes").Negative("No").Value(&ok).Run()
	if err != nil && !errors.Is(err, huh.ErrUserAborted) {
		return err
	}
	if !ok {
		return ErrAborted
	}
	return nil
}
