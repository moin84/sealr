package database

import "testing"

func TestMissingConfiguration(t *testing.T) {
	if _, err := Open(""); err == nil {
		t.Fatal("accepted missing database credentials")
	}
}
