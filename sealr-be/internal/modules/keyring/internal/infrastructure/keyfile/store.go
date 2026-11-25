// Package keyfile reads, writes and destroys master key files on disk.
package keyfile

import (
	"errors"
	"fmt"
	"io"
	"os"

	"sealr/internal/modules/keyring/internal/domain"
)

const maxSize = 4096

// Store reads, writes and destroys master key files on the local file system.
type Store struct{}

func NewStore() Store { return Store{} }

// Write creates path with mode 0600 and writes the encoded key. It refuses
// to overwrite an existing file.
func (Store) Write(path string, mk domain.MasterKey) (err error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			os.Remove(path)
		}
	}()
	if _, err = io.WriteString(f, mk.Encode()+"\n"); err != nil {
		return err
	}
	return f.Sync()
}

// Read loads and parses a key file. Warnings describe non-fatal problems
// such as permissions that let other users read the file.
func (Store) Read(path string) (mk domain.MasterKey, warnings []string, err error) {
	fi, err := os.Stat(path)
	if err != nil {
		return nil, nil, fmt.Errorf("master key file: %w", err)
	}
	if !fi.Mode().IsRegular() {
		return nil, nil, fmt.Errorf("master key file %s is not a regular file", path)
	}
	if fi.Size() > maxSize {
		return nil, nil, fmt.Errorf("master key file %s is too large to be a key", path)
	}
	if perm := fi.Mode().Perm(); perm&0o077 != 0 {
		warnings = append(warnings, fmt.Sprintf("master key file %s is accessible to other users (mode %04o); use 0600", path, perm))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, warnings, fmt.Errorf("master key file: %w", err)
	}
	defer clear(data)
	mk, err = domain.ParseMasterKey(data)
	return mk, warnings, err
}

// Destroy overwrites a regular file with zeros, syncs it and deletes it.
//
// The overwrite is best effort: on copy-on-write filesystems (btrfs, ZFS,
// some overlayfs setups) and on SSDs, old blocks may survive. Deletion is
// what this function guarantees.
func (Store) Destroy(path string) error {
	fi, err := os.Lstat(path)
	if err != nil {
		return err
	}
	var overwriteErr error
	if fi.Mode().IsRegular() {
		overwriteErr = overwrite(path, fi.Size())
	}
	if err := os.Remove(path); err != nil {
		return errors.Join(overwriteErr, err)
	}
	return nil
}

func overwrite(path string, size int64) error {
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.WriteAt(make([]byte, size), 0); err != nil {
		return err
	}
	return f.Sync()
}
