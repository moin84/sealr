package cli

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
	"golang.org/x/term"

	"sealr/backend/protocol/projects"
	"sealr/cli/internal/identity"
)

func read(path string, max int64) ([]byte, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		return nil, errors.New("expected regular file")
	}
	data, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil || int64(len(data)) > max {
		return nil, errors.New("file unreadable or too large")
	}
	return data, nil
}

func replace(path string, data []byte) error {
	if st, err := os.Lstat(path); err == nil && !st.Mode().IsRegular() {
		return errors.New("refusing non-regular destination")
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".sealr-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func passphrase(create bool) (string, error) {
	if path := os.Getenv("SEALR_PASSPHRASE_FILE"); path != "" {
		b, err := read(path, 4096)
		return strings.TrimSuffix(string(b), "\n"), err
	}
	prompt := func() ([]byte, error) {
		fmt.Fprint(os.Stderr, "Passphrase: ")
		p, e := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		return p, e
	}
	p, err := prompt()
	if err != nil {
		return "", err
	}
	if create {
		q, err := prompt()
		if err != nil || !bytes.Equal(p, q) {
			return "", errors.New("passphrases differ")
		}
	}
	return string(p), nil
}

func keys(home string, create bool) (*identity.Keys, error) {
	path := filepath.Join(home, "identity.age")
	if create {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			return nil, errors.New("identity already exists")
		}
	}
	pass, err := passphrase(create)
	if err != nil {
		return nil, err
	}
	if create {
		k, err := identity.Generate()
		if err != nil {
			return nil, err
		}
		data, err := k.Lock(pass)
		if err != nil {
			return nil, err
		}
		return k, replace(path, data)
	}
	data, err := read(path, 4096)
	if err != nil {
		return nil, err
	}
	return identity.Unlock(data, pass)
}

func confirm() error {
	if os.Getenv("SEALR_YES") == "1" {
		return nil
	}
	fmt.Fprint(os.Stderr, "Continue? Type yes: ")
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil || strings.TrimSpace(line) != "yes" {
		return errors.New("cancelled")
	}
	return nil
}

func pull(path string, data []byte) error {
	old, err := read(path, projects.MaxFile)
	missing := os.IsNotExist(err)
	if err != nil && !missing {
		return err
	}
	if err = preview(old, data); err != nil {
		return err
	}
	if err = confirm(); err != nil {
		return err
	}
	check, err := read(path, projects.MaxFile)
	if missing && !os.IsNotExist(err) || !missing && (err != nil || !bytes.Equal(old, check)) {
		return projects.ErrConflict
	}
	return replace(path, data)
}
