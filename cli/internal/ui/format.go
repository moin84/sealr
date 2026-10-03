package ui

import (
	"fmt"
	"sort"
	"time"

	"github.com/charmbracelet/lipgloss"
)

const shortHashLen = 10

// Ago renders a time relative to now, e.g. "5m ago".
func Ago(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		return t.Local().Format("2006-01-02")
	}
}

// ShortHash is the git-style abbreviated commit hash.
func ShortHash(h string) string {
	if len(h) > shortHashLen {
		return h[:shortHashLen]
	}
	return h
}

// PrintKeys prints keys, sorted, with a +/~/- marker.
func PrintKeys(style lipgloss.Style, sign string, keys []string) {
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Println("  " + style.Render(sign+" "+k))
	}
}
