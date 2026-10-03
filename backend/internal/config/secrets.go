package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"
)

// LoadMasterKey decodes a base64 32-byte key given directly or via a file.
func LoadMasterKey(value, file string) ([]byte, error) {
	raw, err := fromValueOrFile("SEALR_MASTER_KEY", value, file)
	if err != nil {
		return nil, err
	}
	key, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return nil, errors.New("SEALR_MASTER_KEY must be base64 (generate one with `sealr-server gen-key`)")
	}
	if len(key) != 32 {
		return nil, fmt.Errorf("SEALR_MASTER_KEY must decode to 32 bytes, got %d", len(key))
	}
	return key, nil
}

func fromValueOrFile(name, value, file string) (string, error) {
	if value != "" && file != "" {
		return "", fmt.Errorf("set only one of %s and %s_FILE", name, name)
	}
	if file != "" {
		b, err := os.ReadFile(file)
		if err != nil {
			return "", fmt.Errorf("reading %s_FILE: %w", name, err)
		}
		value = string(b)
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("%s (or %s_FILE) is required", name, name)
	}
	return value, nil
}
