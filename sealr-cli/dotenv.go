package cli

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"sealr/backend/protocol/projects"
)

type document struct {
	lines   []string
	entries map[string]string
}

var keyPattern = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_]*$")
var errFormat = errors.New("expected unique, single-line KEY=value entries, comments or blank lines")

func parse(b []byte) (document, error) {
	d := document{entries: map[string]string{}}
	if !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 || len(b) > projects.MaxFile {
		return d, errFormat
	}
	for line := range strings.SplitAfterSeq(string(b), "\n") {
		if line == "" {
			continue
		}
		d.lines = append(d.lines, line)
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		key, v, ok := strings.Cut(line, "=")
		if !ok || !keyPattern.MatchString(key) {
			return d, errFormat
		}
		if _, exists := d.entries[key]; exists {
			return d, errFormat
		}
		v = strings.TrimSpace(v)
		if len(v) > 0 && (v[0] == '"' || v[0] == 39) && (len(v) < 2 || v[len(v)-1] != v[0]) {
			return d, errFormat
		}
		d.entries[key] = line
	}
	return d, nil
}

func changes(a, b document) []string {
	var keys []string
	for key, line := range a.entries {
		if b.entries[key] != line {
			keys = append(keys, key)
		}
	}
	for key := range b.entries {
		if a.entries[key] == "" {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return keys
}

func preview(old, next []byte) error {
	a, err := parse(old)
	if err != nil {
		return err
	}
	b, err := parse(next)
	if err != nil {
		return err
	}
	for _, key := range changes(a, b) {
		mark := "~"
		if a.entries[key] == "" {
			mark = "+"
		} else if b.entries[key] == "" {
			mark = "-"
		}
		fmt.Println(mark, key)
	}
	if bytes.Equal(old, next) {
		fmt.Println("identical")
	} else {
		fmt.Println("file bytes differ (values hidden)")
	}
	return nil
}

// Undo restores only entries changed by the selected revision.
func undo(before, after []byte, later [][]byte) ([]byte, error) {
	a, err := parse(before)
	if err != nil {
		return nil, err
	}
	b, err := parse(after)
	if err != nil {
		return nil, err
	}
	keys := changes(a, b)
	if len(keys) == 0 {
		return nil, errors.New("no variable changes to undo")
	}
	current := b
	for _, next := range later {
		current, err = parse(next)
		if err != nil {
			return nil, err
		}
		for _, key := range keys {
			if current.entries[key] != b.entries[key] {
				return nil, projects.ErrConflict
			}
		}
	}
	edits := map[string]string{}
	for _, key := range keys {
		edits[key] = a.entries[key]
	}
	var out strings.Builder
	for _, line := range current.lines {
		key, _, _ := strings.Cut(line, "=")
		if orig, ok := edits[key]; ok {
			line = orig
			delete(edits, key)
		}
		if line == "" {
			continue
		}
		if out.Len() > 0 && !strings.HasSuffix(out.String(), "\n") {
			out.WriteByte('\n')
		}
		out.WriteString(line)
	}
	for _, key := range keys {
		if line := edits[key]; line != "" {
			if out.Len() > 0 && !strings.HasSuffix(out.String(), "\n") {
				out.WriteByte('\n')
			}
			out.WriteString(line)
		}
	}
	return []byte(out.String()), nil
}
