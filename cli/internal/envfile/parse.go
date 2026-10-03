// Package envfile reads and writes .env files.
//
// Values are taken literally: unlike most dotenv libraries there is no
// $VARIABLE interpolation, so a secret such as "pa$$word" round-trips intact.
//
// Supported syntax: blank lines, # comments, optional "export " prefix,
// unquoted values (trailing " #comment" stripped), 'single-quoted' literal
// values, and "double-quoted" values with \n \r \t \" \\ \$ escapes that may
// span multiple lines.
package envfile

import (
	"fmt"
	"regexp"
	"strings"
)

type Pair struct {
	Key   string
	Value string
}

var keyRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*$`)

// Parse parses .env content. Later duplicates of a key override earlier ones.
func Parse(data string) ([]Pair, error) {
	data = strings.ReplaceAll(data, "\r\n", "\n")
	var out []Pair
	index := map[string]int{}
	lines := strings.Split(data, "\n")
	for i := 0; i < len(lines); i++ {
		lineNo := i + 1
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			return nil, fmt.Errorf("line %d: expected KEY=VALUE", lineNo)
		}
		key := strings.TrimSpace(line[:eq])
		if !keyRe.MatchString(key) {
			return nil, fmt.Errorf("line %d: invalid key %q", lineNo, key)
		}
		rest := strings.TrimLeft(line[eq+1:], " \t")

		var value string
		switch {
		case strings.HasPrefix(rest, "'"):
			end := strings.IndexByte(rest[1:], '\'')
			if end < 0 {
				return nil, fmt.Errorf("line %d: unterminated single quote", lineNo)
			}
			value = rest[1 : 1+end]
		case strings.HasPrefix(rest, `"`):
			// Re-join with following raw lines until the closing quote.
			raw := rest[1:]
			for {
				v, ok, err := unescapeUntilQuote(raw)
				if err != nil {
					return nil, fmt.Errorf("line %d: %w", lineNo, err)
				}
				if ok {
					value = v
					break
				}
				i++
				if i >= len(lines) {
					return nil, fmt.Errorf("line %d: unterminated double quote", lineNo)
				}
				raw += "\n" + lines[i]
			}
		default:
			value = rest
			if c := strings.Index(value, " #"); c >= 0 {
				value = value[:c]
			}
			value = strings.TrimSpace(value)
		}

		if j, dup := index[key]; dup {
			out[j].Value = value
		} else {
			index[key] = len(out)
			out = append(out, Pair{Key: key, Value: value})
		}
	}
	return out, nil
}

// unescapeUntilQuote decodes s up to an unescaped '"'. ok is false if no
// closing quote was found.
func unescapeUntilQuote(s string) (string, bool, error) {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '"':
			return b.String(), true, nil
		case '\\':
			if i+1 >= len(s) {
				b.WriteByte('\\')
				continue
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
		default:
			b.WriteByte(c)
		}
	}
	return "", false, nil
}
