// Package config stores the CLI's server URL (~/.sealr/config.json) and its
// login token (OS keychain, or ~/.sealr/credentials as a fallback).
//
// Environment overrides for CI: SEALR_SERVER, SEALR_TOKEN, and
// SEALR_NO_KEYRING=1 to force the file store on headless machines.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/moin84/sealr/cli/internal/securefile"
)

type Config struct {
	Server string `json:"server"`
	Email  string `json:"email,omitempty"`
}

func dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".sealr"), nil
}

func ensureDir() (string, error) {
	d, err := dir()
	if err != nil {
		return "", err
	}
	return d, os.MkdirAll(d, 0o700)
}

func Load() (*Config, error) {
	var c Config
	d, err := dir()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(filepath.Join(d, "config.json"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if len(b) > 0 {
		if err := json.Unmarshal(b, &c); err != nil {
			return nil, fmt.Errorf("reading ~/.sealr/config.json: %w", err)
		}
	}
	if s := os.Getenv("SEALR_SERVER"); s != "" {
		c.Server = s
	}
	return &c, nil
}

func (c *Config) Save() error {
	d, err := ensureDir()
	if err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return securefile.Write(filepath.Join(d, "config.json"), append(b, '\n'))
}
