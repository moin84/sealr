// Package domain defines the audit event.
package domain

import (
	"fmt"
	"strings"
)

// Event records who did what to which target. Details must never contain
// secrets, passwords or key material.
type Event struct {
	Actor      string
	Action     string // dotted, e.g. "super_admin.created"
	TargetType string
	TargetID   string
	Details    map[string]any
}

// Validate checks that every required field is present.
func (e Event) Validate() error {
	required := []struct{ name, value string }{
		{"actor", e.Actor},
		{"action", e.Action},
		{"target type", e.TargetType},
		{"target id", e.TargetID},
	}
	for _, f := range required {
		if strings.TrimSpace(f.value) == "" {
			return fmt.Errorf("%w: %s is required", ErrInvalidEvent, f.name)
		}
	}
	return nil
}
