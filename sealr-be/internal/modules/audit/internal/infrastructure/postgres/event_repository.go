package postgres

import (
	"context"
	"fmt"

	"sealr/internal/modules/audit/internal/domain"
	"sealr/internal/platform/database"
)

// EventRepository appends events to audit.events.
type EventRepository struct {
	db *database.DB
}

func NewEventRepository(db *database.DB) *EventRepository { return &EventRepository{db: db} }

func (r *EventRepository) Append(ctx context.Context, e domain.Event) error {
	q, err := r.db.Querier(ctx)
	if err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `
		INSERT INTO audit.events (actor, action, target_type, target_id, details)
		VALUES ($1, $2, $3, $4, $5)`,
		e.Actor, e.Action, e.TargetType, e.TargetID, e.Details); err != nil {
		return fmt.Errorf("append audit event: %w", err)
	}
	return nil
}
