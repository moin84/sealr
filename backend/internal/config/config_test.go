package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func validConfig() Config {
	c := Default()
	c.SuperAdminCode = "0123456789abcdef"
	return c
}

func TestDefaultsAreValid(t *testing.T) {
	c := validConfig()
	require.NoError(t, c.Validate())
	require.Equal(t, 600, c.RateLimit)
	require.Equal(t, uint32(64*1024), c.Argon2MemoryKiB)
	require.Zero(t, c.AuditRetention)
}

func TestValidateRejectsUnsafeValues(t *testing.T) {
	cases := map[string]func(*Config){
		"short admin code":   func(c *Config) { c.SuperAdminCode = "short" },
		"weak argon2":        func(c *Config) { c.Argon2MemoryKiB = 1024 },
		"zero rate limit":    func(c *Config) { c.RateLimit = 0 },
		"zero auth limit":    func(c *Config) { c.AuthRateLimit = 0 },
		"tiny body limit":    func(c *Config) { c.MaxBodyBytes = 10 },
		"no lockout":         func(c *Config) { c.MaxFailedLogins = 0 },
		"tiny retention":     func(c *Config) { c.AuditRetention = time.Hour },
		"zero session ttl":   func(c *Config) { c.WebSessionTTL = 0 },
		"zero lockout delay": func(c *Config) { c.LockoutDuration = 0 },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			c := validConfig()
			mutate(&c)
			require.Error(t, c.Validate())
		})
	}
}

func TestLoadReadsEnvironment(t *testing.T) {
	t.Setenv("SEALR_DATABASE_URL", "postgres://x")
	t.Setenv("SEALR_MASTER_KEY", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")
	t.Setenv("SEALR_SUPER_ADMIN_CODE", "0123456789abcdef")
	t.Setenv("SEALR_RATE_LIMIT", "3000")
	t.Setenv("SEALR_AUDIT_RETENTION", "2160h")
	t.Setenv("SEALR_LOG_LEVEL", "debug")
	c, err := Load()
	require.NoError(t, err)
	require.Equal(t, 3000, c.RateLimit)
	require.Equal(t, 90*24*time.Hour, c.AuditRetention)
	require.Equal(t, "DEBUG", c.LogLevel.String())
}
