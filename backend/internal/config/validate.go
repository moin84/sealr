package config

import (
	"errors"
	"fmt"
	"time"

	"github.com/moin84/sealr/backend/internal/auth"
)

// Validate rejects values that would leave the server insecure or unusable.
func (c *Config) Validate() error {
	if len(c.SuperAdminCode) < 16 {
		return errors.New("SEALR_SUPER_ADMIN_CODE must be at least 16 characters")
	}
	if err := c.Argon2Params().Validate(); err != nil {
		return fmt.Errorf("SEALR_ARGON2_*: %w", err)
	}
	checks := []struct {
		ok   bool
		name string
		rule string
	}{
		{c.RateLimit >= 1, "SEALR_RATE_LIMIT", "at least 1"},
		{c.AuthRateLimit >= 1, "SEALR_AUTH_RATE_LIMIT", "at least 1"},
		{c.MaxBodyBytes >= 64<<10, "SEALR_MAX_BODY_BYTES", "at least 65536"},
		{c.MaxFailedLogins >= 1, "SEALR_MAX_FAILED_LOGINS", "at least 1"},
		{c.LockoutDuration >= time.Minute, "SEALR_LOCKOUT_DURATION", "at least 1m"},
		{c.WebSessionTTL >= time.Minute, "SEALR_WEB_SESSION_TTL", "at least 1m"},
		{c.CLISessionTTL >= time.Minute, "SEALR_CLI_SESSION_TTL", "at least 1m"},
		{c.InviteTTL >= time.Minute, "SEALR_INVITE_TTL", "at least 1m"},
		{c.AuditRetention == 0 || c.AuditRetention >= 24*time.Hour, "SEALR_AUDIT_RETENTION", "0 (keep forever) or at least 24h"},
	}
	for _, ch := range checks {
		if !ch.ok {
			return fmt.Errorf("%s must be %s", ch.name, ch.rule)
		}
	}
	return nil
}

func (c *Config) Argon2Params() auth.Params {
	return auth.Params{
		MemoryKiB:   c.Argon2MemoryKiB,
		Iterations:  c.Argon2Iterations,
		Parallelism: c.Argon2Parallelism,
	}
}
