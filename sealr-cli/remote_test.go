package cli

import "testing"

func TestEndpoint(t *testing.T) {
	for raw, want := range map[string]string{
		"https://sealr.example":  "https://sealr.example/v1/project",
		"https://sealr.example/": "https://sealr.example/v1/project",
		"http://localhost:8080":  "http://localhost:8080/v1/project",
		"http://127.0.0.1:8080":  "http://127.0.0.1:8080/v1/project",
		"http://[::1]:8080":      "http://[::1]:8080/v1/project",
	} {
		got, err := endpoint(raw)
		if err != nil || got != want {
			t.Fatalf("endpoint(%q) = %q, %v; want %q", raw, got, err, want)
		}
	}
	for _, raw := range []string{
		"", "http://sealr.example", "http://10.0.0.8:8080", "http://localhost.example",
		"ftp://localhost", "https://user@sealr.example", "https://sealr.example/a",
		"https://sealr.example?x=1", "https://sealr.example#x", "https:///path",
	} {
		if got, err := endpoint(raw); err == nil {
			t.Fatalf("endpoint(%q) accepted as %q", raw, got)
		}
	}
}
