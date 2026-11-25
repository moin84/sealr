package database

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestDBWithoutURLIsNotConfigured(t *testing.T) {
	db := New("")
	defer db.Close()
	if err := db.Ping(context.Background()); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("Ping = %v", err)
	}
}

func TestDBDoesNotLeakPasswordOnParseError(t *testing.T) {
	db := New("postgres://u:topsecret@host:notaport/x")
	defer db.Close()
	err := db.Ping(context.Background())
	if err == nil || strings.Contains(err.Error(), "topsecret") {
		t.Fatalf("Ping = %v", err)
	}
}
