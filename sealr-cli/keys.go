package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"golang.org/x/term"

	"sealr/backend/protocol/projects"
)

// keyCommand adopts the prototype's single-key workflow on top of local
// snapshots. Values never leave the encrypted file except to this terminal.
func (s *session) keyCommand(op, env string, args []string) error {
	current, exists := s.state.Files[env]
	var plain []byte
	var err error
	if exists {
		plain, err = s.decryptSnapshot(env, current)
		if err != nil {
			return err
		}
	}
	switch op {
	case "keys":
		if !exists {
			return errors.New("environment has no revisions")
		}
		keys, err := keyNames(plain)
		if err != nil {
			return err
		}
		for _, key := range keys {
			fmt.Println(key)
		}
		return nil
	case "get":
		if !exists {
			return errors.New("environment has no revisions")
		}
		value, err := keyValue(plain, args[0])
		if err != nil {
			return err
		}
		fmt.Println(value)
		return nil
	case "set":
		if s.state.Members[s.k.ID()] != projects.Owner && s.state.Members[s.k.ID()] != projects.Admin && s.state.Members[s.k.ID()] != projects.Editor {
			return projects.ErrDenied
		}
		value, err := readSetValue(args[1:])
		if err != nil {
			return err
		}
		next, err := setKey(plain, args[0], value)
		if err != nil {
			return err
		}
		return s.saveSnapshot(env, plain, next)
	case "unset":
		if s.state.Members[s.k.ID()] != projects.Owner && s.state.Members[s.k.ID()] != projects.Admin && s.state.Members[s.k.ID()] != projects.Editor {
			return projects.ErrDenied
		}
		if !exists {
			return errors.New("environment has no revisions")
		}
		next, err := unsetKey(plain, args[0])
		if err != nil {
			return err
		}
		return s.saveSnapshot(env, plain, next)
	}
	return Usage
}

func readSetValue(args []string) (string, error) {
	if len(args) == 1 && args[0] != "-" {
		return args[0], nil
	}
	if len(args) == 0 {
		if !term.IsTerminal(int(os.Stdin.Fd())) {
			return "", errors.New("pass VALUE or - to read stdin")
		}
		fmt.Fprint(os.Stderr, "Value: ")
		value, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		return string(value), err
	}
	data, err := io.ReadAll(io.LimitReader(os.Stdin, projects.MaxFile+2))
	if err != nil || len(data) > projects.MaxFile+1 {
		return "", errors.New("value unreadable or too large")
	}
	if bytes.HasSuffix(data, []byte("\r\n")) {
		data = data[:len(data)-2]
	} else if bytes.HasSuffix(data, []byte("\n")) {
		data = data[:len(data)-1]
	}
	return string(data), nil
}

func (s *session) saveSnapshot(env string, current, next []byte) error {
	if err := preview(current, next); err != nil {
		return err
	}
	if bytes.Equal(current, next) {
		return nil
	}
	if err := confirm(); err != nil {
		return err
	}
	cipher, err := s.encryptSnapshot(env, next)
	if err != nil {
		return err
	}
	event := projects.Event{Files: map[string][]byte{env: cipher}}
	if s.v2 {
		event.Kind = projects.SnapshotKind
		event.Environment = env
	}
	return s.publish(event)
}

func keyNames(data []byte) ([]string, error) {
	d, err := parse(data)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(d.entries))
	for key := range d.entries {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys, nil
}

func keyValue(data []byte, key string) (string, error) {
	d, err := parse(data)
	if err != nil {
		return "", err
	}
	line, ok := d.entries[key]
	if !ok {
		return "", fmt.Errorf("key %q not found", key)
	}
	return decodeValue(line)
}

// decodeValue reads the literal value of one entry. Values are never
// interpolated or executed; single quotes are literal, double quotes use the
// common backslash escapes, and unquoted inline " #" comments are stripped.
func decodeValue(line string) (string, error) {
	_, raw, ok := strings.Cut(line, "=")
	if !ok {
		return "", errFormat
	}
	raw = strings.TrimSpace(raw)
	if len(raw) >= 2 && raw[0] == '\'' && raw[len(raw)-1] == '\'' {
		return raw[1 : len(raw)-1], nil
	}
	if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' {
		return unescapeDouble(raw[1 : len(raw)-1])
	}
	if i := strings.Index(raw, " #"); i >= 0 {
		raw = raw[:i]
	}
	return strings.TrimSpace(raw), nil
}

func unescapeDouble(s string) (string, error) {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c != '\\' {
			b.WriteByte(c)
			continue
		}
		if i+1 >= len(s) {
			return "", errFormat
		}
		i++
		switch s[i] {
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case '"', '\\', '$', '`', '\'':
			b.WriteByte(s[i])
		default:
			b.WriteByte('\\')
			b.WriteByte(s[i])
		}
	}
	return b.String(), nil
}

func setKey(data []byte, key, value string) ([]byte, error) {
	if !keyPattern.MatchString(key) {
		return nil, errors.New("invalid key")
	}
	if strings.ContainsAny(value, "\r\n\x00") {
		return nil, errors.New("value must be a single line")
	}
	d, err := parse(data)
	if err != nil {
		return nil, err
	}
	line := key + "=" + value
	var out strings.Builder
	replaced := false
	for _, existing := range d.lines {
		if existingKey(existing) == key {
			ending := lineEnding(existing)
			out.WriteString(line + ending)
			replaced = true
			continue
		}
		out.WriteString(existing)
	}
	if !replaced {
		if out.Len() > 0 && !strings.HasSuffix(out.String(), "\n") {
			out.WriteByte('\n')
		}
		out.WriteString(line + "\n")
	}
	next := []byte(out.String())
	if _, err = parse(next); err != nil {
		return nil, err
	}
	return next, nil
}

func unsetKey(data []byte, key string) ([]byte, error) {
	d, err := parse(data)
	if err != nil {
		return nil, err
	}
	if _, ok := d.entries[key]; !ok {
		return nil, fmt.Errorf("key %q not found", key)
	}
	var out strings.Builder
	for _, line := range d.lines {
		if existingKey(line) != key {
			out.WriteString(line)
		}
	}
	next := []byte(out.String())
	if _, err = parse(next); err != nil {
		return nil, err
	}
	return next, nil
}

func existingKey(line string) string {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, "#") {
		return ""
	}
	key, _, ok := strings.Cut(line, "=")
	if !ok {
		return ""
	}
	return key
}

func lineEnding(line string) string {
	switch {
	case strings.HasSuffix(line, "\r\n"):
		return "\r\n"
	case strings.HasSuffix(line, "\n"):
		return "\n"
	default:
		return ""
	}
}
