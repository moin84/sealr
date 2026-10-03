package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/zalando/go-keyring"

	"github.com/moin84/sealr/cli/internal/securefile"
)

const keyringService = "sealr"

func useKeyring() bool { return os.Getenv("SEALR_NO_KEYRING") == "" }

// Token returns the stored token for server ("" if none).
func Token(server string) (string, error) {
	if t := os.Getenv("SEALR_TOKEN"); t != "" {
		return t, nil
	}
	if useKeyring() {
		if t, err := keyring.Get(keyringService, server); err == nil {
			return t, nil
		}
	}
	creds, err := readCredentials()
	return creds[server], err
}

// SaveToken stores the token, preferring the OS keychain, and reports where.
func SaveToken(server, token string) (string, error) {
	if useKeyring() {
		if err := keyring.Set(keyringService, server, token); err == nil {
			return "OS keychain", nil
		}
	}
	return "~/.sealr/credentials", updateCredentials(func(m map[string]string) { m[server] = token })
}

// DeleteToken removes the token from both stores.
func DeleteToken(server string) error {
	if useKeyring() {
		// An error means no keychain or no entry; the file store is cleared either way.
		_ = keyring.Delete(keyringService, server)
	}
	return updateCredentials(func(m map[string]string) { delete(m, server) })
}

func credentialsPath() (string, error) {
	d, err := dir()
	return filepath.Join(d, "credentials"), err
}

func readCredentials() (map[string]string, error) {
	creds := map[string]string{}
	p, err := credentialsPath()
	if err != nil {
		return creds, err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return creds, nil
	}
	if err != nil {
		return creds, err
	}
	return creds, json.Unmarshal(b, &creds)
}

func updateCredentials(fn func(map[string]string)) error {
	creds, err := readCredentials()
	if err != nil {
		return err
	}
	fn(creds)
	p, err := credentialsPath()
	if err != nil {
		return err
	}
	if len(creds) == 0 {
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	if _, err := ensureDir(); err != nil {
		return err
	}
	b, err := json.Marshal(creds)
	if err != nil {
		return err
	}
	return securefile.Write(p, b)
}
