package application

import (
	"context"
	"errors"
	"testing"

	"sealr/internal/modules/audit/internal/domain"
)

type memEvents struct{ events []domain.Event }

func (m *memEvents) Append(_ context.Context, e domain.Event) error {
	m.events = append(m.events, e)
	return nil
}

func TestRecord(t *testing.T) {
	repo := &memEvents{}
	svc := NewRecorderService(repo)

	if err := svc.Record(context.Background(), domain.Event{Action: "x"}); !errors.Is(err, domain.ErrInvalidEvent) {
		t.Fatalf("invalid event: got %v", err)
	}
	if len(repo.events) != 0 {
		t.Fatal("invalid event was stored")
	}

	err := svc.Record(context.Background(), domain.Event{Actor: "a", Action: "x.y", TargetType: "user", TargetID: "1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(repo.events) != 1 || repo.events[0].Details == nil {
		t.Fatalf("stored %+v; Details must default to an empty map", repo.events)
	}
}
