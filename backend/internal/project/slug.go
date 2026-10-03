package project

import (
	"regexp"
	"strings"
)

const maxSlugLen = 48

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

// slugify turns a project name into a URL- and CLI-friendly identifier.
func slugify(name string) string {
	s := strings.Trim(nonSlugChars.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if len(s) > maxSlugLen {
		s = strings.TrimRight(s[:maxSlugLen], "-")
	}
	if s == "" {
		s = "project"
	}
	return s
}
