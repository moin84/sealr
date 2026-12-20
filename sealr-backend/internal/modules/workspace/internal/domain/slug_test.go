package domain

import (
	"strings"
	"testing"
)

func TestSlug(t *testing.T) {
	long := strings.Repeat("a", 70)
	cases := map[string]string{
		"Payments API":    "payments-api",
		"  my_project!! ": "my-project",
		"42 Service":      "p-42-service",
		"---":             "project",
		"One---Two":       "one-two",
		long:              strings.Repeat("a", 63),
	}
	for input, want := range cases {
		if got := Slug(input); got != want {
			t.Errorf("Slug(%q) = %q, want %q", input, got, want)
		}
	}
	if CandidateSlug("payments", 2) != "payments-2" {
		t.Fatal("suffix missing")
	}
	if got := CandidateSlug(long, 2); len(got) > maxSlug || got[len(got)-2:] != "-2" {
		t.Fatalf("suffixed slug too long: %q", got)
	}
}
