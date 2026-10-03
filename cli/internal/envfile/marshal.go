package envfile

import (
	"sort"
	"strings"
)

// Marshal renders pairs as a .env file, sorted by key. Values are always
// double-quoted and escaped so any content round-trips through Parse.
func Marshal(pairs []Pair) string {
	sorted := append([]Pair(nil), pairs...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Key < sorted[j].Key })
	var b strings.Builder
	for _, p := range sorted {
		b.WriteString(p.Key)
		b.WriteString(`="`)
		for _, r := range p.Value {
			switch r {
			case '\\':
				b.WriteString(`\\`)
			case '"':
				b.WriteString(`\"`)
			case '\n':
				b.WriteString(`\n`)
			case '\r':
				b.WriteString(`\r`)
			case '$':
				b.WriteString(`\$`)
			case '`':
				b.WriteString("\\`")
			default:
				b.WriteRune(r)
			}
		}
		b.WriteString("\"\n")
	}
	return b.String()
}
