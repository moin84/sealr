// Package config loads server configuration from the environment.
// Secrets can be given directly or as *_FILE paths (for Docker secrets).
// Every setting has a default sized for a small team; see Validate for bounds.
package config

import (
	"log/slog"
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	// DatabaseURL is a Postgres URL. Pool size is set in the URL itself,
	// e.g. ?pool_max_conns=20 (pgx defaults to max(4, CPUs)).
	DatabaseURL     string `env:"SEALR_DATABASE_URL"`
	DatabaseURLFile string `env:"SEALR_DATABASE_URL_FILE"`

	MasterKey     string `env:"SEALR_MASTER_KEY"`
	MasterKeyFile string `env:"SEALR_MASTER_KEY_FILE"`

	SuperAdminCode     string `env:"SEALR_SUPER_ADMIN_CODE"`
	SuperAdminCodeFile string `env:"SEALR_SUPER_ADMIN_CODE_FILE"`

	ListenAddr string     `env:"SEALR_LISTEN_ADDR" envDefault:":8080"`
	LogLevel   slog.Level `env:"SEALR_LOG_LEVEL" envDefault:"info"`

	// CookieSecure marks session cookies Secure and uses the __Host- prefix.
	// Only disable for plain-http local development.
	CookieSecure bool `env:"SEALR_COOKIE_SECURE" envDefault:"true"`

	// TrustProxy makes the server read the client IP from X-Forwarded-For.
	// Enable only when running behind a reverse proxy you control (e.g. Caddy).
	TrustProxy bool `env:"SEALR_TRUST_PROXY" envDefault:"false"`

	// TrustedOrigins are extra origins allowed to make cookie-authenticated
	// cross-origin requests (e.g. the Vite dev server).
	TrustedOrigins []string `env:"SEALR_TRUSTED_ORIGINS" envSeparator:","`

	WebSessionTTL time.Duration `env:"SEALR_WEB_SESSION_TTL" envDefault:"12h"`
	CLISessionTTL time.Duration `env:"SEALR_CLI_SESSION_TTL" envDefault:"720h"`
	InviteTTL     time.Duration `env:"SEALR_INVITE_TTL" envDefault:"168h"`

	// Requests per minute per client IP. Raise RateLimit when many users
	// share one IP (office NAT, VPN).
	RateLimit     int   `env:"SEALR_RATE_LIMIT" envDefault:"600"`
	AuthRateLimit int   `env:"SEALR_AUTH_RATE_LIMIT" envDefault:"10"`
	MaxBodyBytes  int64 `env:"SEALR_MAX_BODY_BYTES" envDefault:"4194304"`

	MaxFailedLogins int32         `env:"SEALR_MAX_FAILED_LOGINS" envDefault:"10"`
	LockoutDuration time.Duration `env:"SEALR_LOCKOUT_DURATION" envDefault:"15m"`

	// Argon2id cost for new password hashes. Each concurrent login uses
	// Argon2MemoryKiB of RAM, so size the container memory to match.
	Argon2MemoryKiB   uint32 `env:"SEALR_ARGON2_MEMORY_KIB" envDefault:"65536"`
	Argon2Iterations  uint32 `env:"SEALR_ARGON2_ITERATIONS" envDefault:"3"`
	Argon2Parallelism uint8  `env:"SEALR_ARGON2_PARALLELISM" envDefault:"4"`

	// AuditRetention deletes audit log entries older than this; 0 keeps them
	// forever. Secret commit history is always kept.
	AuditRetention time.Duration `env:"SEALR_AUDIT_RETENTION" envDefault:"0"`

	// Decoded values, filled by Load.
	MasterKeyBytes []byte `env:"-"`
}

// Default returns the configuration with every default applied and no
// environment read. Tests start from it.
func Default() Config {
	var c Config
	if err := env.ParseWithOptions(&c, env.Options{Environment: map[string]string{}}); err != nil {
		panic(err) // only reachable if a default above is malformed
	}
	return c
}

// LoadDB loads only what database commands (migrate) need.
func LoadDB() (*Config, error) {
	var c Config
	if err := env.Parse(&c); err != nil {
		return nil, err
	}
	var err error
	if c.DatabaseURL, err = fromValueOrFile("SEALR_DATABASE_URL", c.DatabaseURL, c.DatabaseURLFile); err != nil {
		return nil, err
	}
	return &c, nil
}

// Load loads and validates the full server configuration.
func Load() (*Config, error) {
	c, err := LoadDB()
	if err != nil {
		return nil, err
	}
	if c.SuperAdminCode, err = fromValueOrFile("SEALR_SUPER_ADMIN_CODE", c.SuperAdminCode, c.SuperAdminCodeFile); err != nil {
		return nil, err
	}
	if c.MasterKeyBytes, err = LoadMasterKey(c.MasterKey, c.MasterKeyFile); err != nil {
		return nil, err
	}
	c.MasterKey = ""
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return c, nil
}
