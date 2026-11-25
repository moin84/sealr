package application

import (
	"context"

	"sealr/internal/modules/audit/internal/domain"
)

// RecorderService records audit events.
type RecorderService struct {
	events EventRepository
}

func NewRecorderService(events EventRepository) *RecorderService {
	return &RecorderService{events: events}
}

// Record validates and appends an event. It joins the caller's transaction
// when ctx carries one, so the entry commits or rolls back with the change it
// describes.
func (s *RecorderService) Record(ctx context.Context, e domain.Event) error {
	if err := e.Validate(); err != nil {
		return err
	}
	if e.Details == nil {
		e.Details = map[string]any{}
	}
	return s.events.Append(ctx, e)
}
