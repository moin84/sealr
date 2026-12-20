package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"sealr/backend/protocol/projects"
)

// endpoint accepts HTTPS origins and, for the Caddy-free development stack,
// plain HTTP origins on loopback only. Signed payloads and local verification
// still apply, but loopback HTTP is for disposable local development.
func endpoint(raw string) (string, error) {
	const invalid = "set SEALR_URL to the HTTPS origin (HTTP is allowed only for loopback development)"
	u, err := url.Parse(raw)
	if err != nil {
		return "", errors.New(invalid)
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)
	if u.Scheme != "https" && u.Scheme != "http" {
		return "", errors.New(invalid)
	}
	if u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Path != "" && u.Path != "/" {
		return "", errors.New(invalid)
	}
	if u.Scheme == "http" {
		switch u.Hostname() {
		case "localhost", "127.0.0.1", "::1":
		default:
			return "", errors.New(invalid)
		}
	}
	u.Path = "/v1/project"
	return u.String(), nil
}

func exchange(req projects.Request) ([]projects.Event, error) {
	target, err := endpoint(os.Getenv("SEALR_URL"))
	if err != nil {
		return nil, err
	}
	client := http.Client{Timeout: 45 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Post(target, "application/json", bytes.NewReader(projects.Encode(req)))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case 200:
	case 403:
		return nil, projects.ErrDenied
	case 409:
		return nil, projects.ErrConflict
	default:
		return nil, fmt.Errorf("server status %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, projects.MaxHistory+2))
	if err != nil || len(b) > projects.MaxHistory+1 {
		return nil, projects.ErrInvalid
	}
	var events []projects.Event
	if json.Unmarshal(b, &events) != nil || len(events) == 0 || len(events) > projects.MaxEvents {
		return nil, projects.ErrInvalid
	}
	return events, nil
}
