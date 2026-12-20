package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"sealr/backend/protocol/projects"
)

func TestUndo(t *testing.T) {
	a := []byte("ONE=1\nDROP=2\n")
	b := []byte("ONE=2\nNEW=3\n")
	got, err := undo(a, b, [][]byte{[]byte("ONE=2\nNEW=3\nSAFE=4\n")})
	if err != nil || string(got) != "ONE=1\nSAFE=4\nDROP=2\n" {
		t.Fatalf("%q %v", got, err)
	}
	if _, err = undo(a, b, [][]byte{[]byte("ONE=3\nNEW=3\n"), b}); err == nil {
		t.Fatal("overlap missed")
	}
}

func TestLocalFiles(t *testing.T) {
	dir := t.TempDir()
	dst := filepath.Join(dir, "out")
	link := filepath.Join(dir, "link")
	if err := replace(dst, []byte("old")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dst, link); err != nil {
		t.Fatal(err)
	}
	if err := replace(link, []byte("new")); err == nil {
		t.Fatal("symlink overwritten")
	}
	if _, err := read(link, 20); err == nil {
		t.Fatal("symlink read")
	}
	st, err := os.Stat(dst)
	if err != nil || st.Mode().Perm() != 0600 {
		t.Fatal("permissions")
	}
	data, err := os.ReadFile(dst)
	if err != nil || string(data) != "old" {
		t.Fatal("destination changed")
	}
}

func TestDotenv(t *testing.T) {
	for _, bad := range [][]byte{[]byte("A=1\nA=2"), []byte("A='hello\nworld'"), bytes.Repeat([]byte("x"), projects.MaxFile+1), {0}} {
		if _, err := parse(bad); err == nil {
			t.Fatal("unexpected valid input")
		}
	}
	for _, good := range []string{"", "# comment\r\nA=1\r\n", "A=$(echo nope)"} {
		if _, err := parse([]byte(good)); err != nil {
			t.Fatal(err)
		}
	}
}

func FuzzDotenv(f *testing.F) {
	f.Add([]byte("A=B\n"))
	f.Fuzz(func(t *testing.T, data []byte) { _, _ = parse(data) })
}

func TestKeyEdits(t *testing.T) {
	start := []byte("# keep me\r\nAPI_KEY=first\r\nOTHER='literal $value'\r\nQUOTED=\"line\\nnext\"\r\nINLINE=plain # note\r\n")
	next, err := setKey(start, "API_KEY", "second")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(next, []byte("\r\nAPI_KEY=second\r\n")) || !bytes.Contains(next, []byte("# keep me\r\n")) {
		t.Fatalf("existing key was not replaced in place: %q", next)
	}
	keys, err := keyNames(next)
	if err != nil || len(keys) != 4 || keys[0] != "API_KEY" {
		t.Fatalf("keys %v %v", keys, err)
	}
	for key, want := range map[string]string{"API_KEY": "second", "OTHER": "literal $value", "QUOTED": "line\nnext", "INLINE": "plain"} {
		got, err := keyValue(next, key)
		if err != nil || got != want {
			t.Fatalf("%s = %q (%v), want %q", key, got, err, want)
		}
	}
	added, err := setKey(next, "NEW_KEY", "value")
	if err != nil || !bytes.HasSuffix(added, []byte("NEW_KEY=value\n")) {
		t.Fatalf("append failed: %q %v", added, err)
	}
	unset, err := unsetKey(added, "NEW_KEY")
	if err != nil || bytes.Contains(unset, []byte("NEW_KEY")) {
		t.Fatalf("unset failed: %q %v", unset, err)
	}
	if _, err = setKey([]byte("BAD=1"), "BAD", "line\nbreak"); err == nil {
		t.Fatal("multiline value accepted")
	}
	if _, err = setKey([]byte("A=1"), "1BAD", "x"); err == nil {
		t.Fatal("invalid key accepted")
	}
	if _, err = unsetKey([]byte("A=1"), "MISSING"); err == nil {
		t.Fatal("missing key accepted")
	}
}

func TestReportExcludesSnapshot(t *testing.T) {
	const marker = "SYNTHETIC_MARKER"
	state := projects.New("demo")
	state.Files["production"] = []byte(marker)
	s := session{state: state, log: []projects.Event{{Project: "demo", Files: state.Files}}}
	page, err := s.report()
	if err != nil || bytes.Contains(page, []byte(marker)) || !bytes.Contains(page, []byte(s.log[0].ID())) {
		t.Fatal("report must include the revision hash and omit file data")
	}
}
