package audit

import (
	"context"

	"sealr/internal/modules/audit/internal/domain"
)

// Event is an audit log entry. Details must never contain secrets.
type Event = domain.Event

// ErrInvalidEvent is returned for events missing required fields.
var ErrInvalidEvent = domain.ErrInvalidEvent

// Recorder appends audit events. Called inside a transaction, the event
// commits or rolls back with it.
type Recorder interface {
	Record(ctx context.Context, e Event) error
}
