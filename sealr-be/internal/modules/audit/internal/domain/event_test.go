package domain

import (
	"errors"
	"testing"
)

func TestEventValidate(t *testing.T) {
	valid := Event{Actor: "a", Action: "x.y", TargetType: "user", TargetID: "1"}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*Event){
		"actor":       func(e *Event) { e.Actor = " " },
		"action":      func(e *Event) { e.Action = "" },
		"target type": func(e *Event) { e.TargetType = "" },
		"target id":   func(e *Event) { e.TargetID = "" },
	} {
		e := valid
		mutate(&e)
		if err := e.Validate(); !errors.Is(err, ErrInvalidEvent) {
			t.Errorf("missing %s: got %v", name, err)
		}
	}
}
