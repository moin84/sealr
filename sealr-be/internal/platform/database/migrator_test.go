package database

import (
	"testing"
	"testing/fstest"
)

func TestMigratorValidateSources(t *testing.T) {
	fs := fstest.MapFS{"0001_x.sql": {Data: []byte("SELECT 1")}}
	cases := map[string][]MigrationSource{
		"empty module name": {{Module: "", FS: fs}},
		"nil fs":            {{Module: "a"}},
		"duplicate module":  {{Module: "a", FS: fs}, {Module: "a", FS: fs}},
	}
	for name, sources := range cases {
		if err := NewMigrator(New(""), sources...).validate(); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	if err := NewMigrator(New(""), MigrationSource{Module: "a", FS: fs}).validate(); err != nil {
		t.Fatal(err)
	}
}
