package project

import "testing"

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Billing API":    "billing-api",
		"  Web   App!! ": "web-app",
		"ÜBER*":          "ber",
		"***":            "project",
		"a-very-long-name-that-goes-on-and-on-and-on-forever-and-ever": "a-very-long-name-that-goes-on-and-on-and-on-fore",
	}
	for in, want := range cases {
		if got := slugify(in); got != want {
			t.Errorf("slugify(%q) = %q, want %q", in, got, want)
		}
	}
}
