// Package securefile writes files that may contain secrets.
package securefile

import "github.com/google/renameio/v2"

// Write atomically replaces path with data, always with mode 0600, even if
// the file already existed with wider permissions.
func Write(path string, data []byte) error {
	f, err := renameio.NewPendingFile(path, renameio.WithStaticPermissions(0o600))
	if err != nil {
		return err
	}
	defer f.Cleanup()
	if _, err := f.Write(data); err != nil {
		return err
	}
	return f.CloseAtomicallyReplace()
}
