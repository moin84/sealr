// Package application holds the audit use cases and the ports they need.
package application

import (
	"context"

	"sealr/internal/modules/audit/internal/domain"
)

// EventRepository persists audit events. Implementations must be append-only.
type EventRepository interface {
	Append(ctx context.Context, e domain.Event) error
}
