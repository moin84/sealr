package domain

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"sealr/backend/protocol/web"
)

const maxSlug = 63

func NormalizeProjectName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if !utf8.ValidString(name) || utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 80 {
		return "", web.ErrInvalid
	}
	return name, nil
}

// Slug converts a project name to the shared lowercase project identifier form.
func Slug(name string) string {
	var b strings.Builder
	lastHyphen := false
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
			lastHyphen = false
			continue
		}
		if !lastHyphen && b.Len() > 0 {
			b.WriteByte('-')
			lastHyphen = true
		}
	}
	slug := strings.Trim(b.String(), "-")
	if slug == "" {
		slug = "project"
	}
	if slug[0] < 'a' || slug[0] > 'z' {
		slug = "p-" + slug
	}
	if len(slug) > maxSlug {
		slug = strings.TrimRight(slug[:maxSlug], "-")
	}
	if slug == "" {
		slug = "project"
	}
	return slug
}

func CandidateSlug(base string, n int) string {
	if n <= 1 {
		return base
	}
	suffix := "-" + strconv.Itoa(n)
	if len(base)+len(suffix) > maxSlug {
		base = strings.TrimRight(base[:maxSlug-len(suffix)], "-")
	}
	return base + suffix
}
