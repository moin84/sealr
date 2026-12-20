package report

import (
	"bytes"
	"testing"
)

func TestMetadataOnly(t *testing.T) {
	page, err := Report("sample", "head", map[string]string{"<script>": "reader"}, []Revision{{Hash: "test-revision", Author: "user", Environments: []string{"production"}}})
	if err != nil || bytes.Contains(page, []byte("<script>")) || !bytes.Contains(page, []byte("test-revision")) || !bytes.Contains(page, []byte("reader")) {
		t.Fatal("unsafe or incomplete report")
	}
}

func TestReportActions(t *testing.T) {
	events := []Revision{
		{Hash: "genesis", Author: "owner", Role: "owner", Target: "owner"},
		{Hash: "grant", Author: "owner", Role: "editor", Target: "member", Environments: []string{"development", "staging"}},
		{Hash: "update", Author: "member", Environments: []string{"development"}},
		{Hash: "remove", Author: "owner", Role: "remove", Target: "member", Environments: []string{"development", "staging"}},
	}
	page, err := Report("sample", "remove", map[string]string{"owner": "owner"}, events)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Created project", "Granted editor", "Updated development", "Removed member", "4 revisions"} {
		if !bytes.Contains(page, []byte(want)) {
			t.Fatalf("report missing %q", want)
		}
	}
}
