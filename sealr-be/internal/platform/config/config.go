// Package config loads process configuration from the environment. It is the
// only package that knows environment variable names.
package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"sort"
	"strings"
)

// Environment variables.
const (
	// EnvAppEnv selects the deployment environment: "development" or "production".
	EnvAppEnv = "SEALR_ENV"

	// EnvDatabaseURL is a full Postgres URL. When set, the SEALR_DB_* variables are ignored.
	EnvDatabaseURL = "SEALR_DATABASE_URL"

	EnvDBHost         = "SEALR_DB_HOST"
	EnvDBPort         = "SEALR_DB_PORT"
	EnvDBUser         = "SEALR_DB_USER"
	EnvDBPassword     = "SEALR_DB_PASSWORD"
	EnvDBPasswordFile = "SEALR_DB_PASSWORD_FILE" // e.g. a Docker/Kubernetes secret
	EnvDBName         = "SEALR_DB_NAME"
	EnvDBSSLMode      = "SEALR_DB_SSLMODE"

	EnvMasterKeyFile = "SEALR_MASTER_KEY_FILE"
)

// Environment is the deployment environment.
type Environment string

const (
	Development Environment = "development"
	Production  Environment = "production"
)

// defaultSSLMode is per environment: production requires TLS unless told
// otherwise; development talks to a local container without it.
var defaultSSLMode = map[Environment]string{
	Development: "disable",
	Production:  "require",
}

const defaultDBPort = "5432"

var validSSLModes = map[string]bool{
	"disable": true, "allow": true, "prefer": true, "require": true, "verify-ca": true, "verify-full": true,
}

// ErrInvalid is returned for inconsistent or malformed configuration.
var ErrInvalid = errors.New("invalid configuration")

// Config is the process configuration.
type Config struct {
	// Env is the deployment environment. It defaults to Production so that an
	// unset variable never weakens security.
	Env Environment
	// DatabaseURL is the Postgres connection string, built from SEALR_DB_*
	// or taken from SEALR_DATABASE_URL. Empty if no database is configured.
	DatabaseURL string
	// MasterKeyFile is the default path for commands that read the master key.
	MasterKeyFile string
}

// Source abstracts the environment and file system for testing.
type Source struct {
	Getenv   func(string) string
	ReadFile func(string) ([]byte, error)
}

// FromEnv loads configuration from the process environment.
func FromEnv() (Config, error) {
	return Load(Source{Getenv: os.Getenv, ReadFile: os.ReadFile})
}

// Load reads and validates configuration from src.
func Load(src Source) (Config, error) {
	env, err := environment(src.Getenv(EnvAppEnv))
	if err != nil {
		return Config{}, err
	}
	dbURL, err := databaseURL(src, env)
	if err != nil {
		return Config{}, err
	}
	return Config{
		Env:           env,
		DatabaseURL:   dbURL,
		MasterKeyFile: strings.TrimSpace(src.Getenv(EnvMasterKeyFile)),
	}, nil
}

func environment(v string) (Environment, error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "", "prod", "production":
		return Production, nil
	case "dev", "development":
		return Development, nil
	}
	return "", fmt.Errorf("%w: %s=%q must be development or production", ErrInvalid, EnvAppEnv, v)
}

func databaseURL(src Source, env Environment) (string, error) {
	if u := strings.TrimSpace(src.Getenv(EnvDatabaseURL)); u != "" {
		return u, nil
	}

	host := strings.TrimSpace(src.Getenv(EnvDBHost))
	port := orDefault(src.Getenv(EnvDBPort), defaultDBPort)
	user := strings.TrimSpace(src.Getenv(EnvDBUser))
	name := strings.TrimSpace(src.Getenv(EnvDBName))
	sslMode := orDefault(src.Getenv(EnvDBSSLMode), defaultSSLMode[env])
	password, err := dbPassword(src)
	if err != nil {
		return "", err
	}

	if host == "" && user == "" && name == "" && password == "" {
		return "", nil // not configured; commands that need a database will say so
	}
	var missing []string
	for env, v := range map[string]string{EnvDBHost: host, EnvDBUser: user, EnvDBName: name} {
		if v == "" {
			missing = append(missing, env)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return "", fmt.Errorf("%w: missing %s", ErrInvalid, strings.Join(missing, ", "))
	}
	if !validSSLModes[sslMode] {
		return "", fmt.Errorf("%w: %s=%q is not a valid sslmode", ErrInvalid, EnvDBSSLMode, sslMode)
	}

	// Build with net/url so special characters in the password are escaped.
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, password),
		Host:     net.JoinHostPort(host, port),
		Path:     "/" + name,
		RawQuery: url.Values{"sslmode": {sslMode}}.Encode(),
	}
	if password == "" {
		u.User = url.User(user)
	}
	return u.String(), nil
}

func dbPassword(src Source) (string, error) {
	inline := src.Getenv(EnvDBPassword)
	path := strings.TrimSpace(src.Getenv(EnvDBPasswordFile))
	switch {
	case inline != "" && path != "":
		return "", fmt.Errorf("%w: set only one of %s and %s", ErrInvalid, EnvDBPassword, EnvDBPasswordFile)
	case path == "":
		return inline, nil
	}
	b, err := src.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("%w: read %s: %v", ErrInvalid, EnvDBPasswordFile, err)
	}
	return strings.TrimRight(string(b), "\r\n"), nil
}

func orDefault(v, def string) string {
	if v = strings.TrimSpace(v); v != "" {
		return v
	}
	return def
}
