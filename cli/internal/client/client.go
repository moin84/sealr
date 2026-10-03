// Package client builds an authenticated API client for the CLI and
// resolves which env file a command targets.
package client

import (
	"context"
	"crypto/tls"
	"errors"
	"net/http"
	"time"

	"github.com/moin84/sealr/cli/internal/api"
	"github.com/moin84/sealr/cli/internal/config"
	"github.com/moin84/sealr/cli/internal/ui"
)

const requestTimeout = 30 * time.Second

var ErrNotLoggedIn = errors.New("not logged in; run `sealr login` first")

// Client is an API client bound to one server.
type Client struct {
	*api.ClientWithResponses
	Config *config.Config
	Server string
}

// New builds a client. serverOverride replaces the configured server; with
// requireLogin, the stored token is attached and must exist.
func New(serverOverride, userAgent string, requireLogin bool) (*Client, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	server, err := resolveServer(cfg, serverOverride, requireLogin)
	if err != nil {
		return nil, err
	}
	token := ""
	if requireLogin {
		if token, err = config.Token(server); err != nil {
			return nil, err
		}
		if token == "" {
			return nil, ErrNotLoggedIn
		}
	}
	c, err := api.NewClientWithResponses(server, api.WithHTTPClient(httpClient()),
		api.WithRequestEditorFn(func(_ context.Context, r *http.Request) error {
			r.Header.Set("User-Agent", userAgent)
			if token != "" {
				r.Header.Set("Authorization", "Bearer "+token)
			}
			return nil
		}))
	if err != nil {
		return nil, err
	}
	return &Client{ClientWithResponses: c, Config: cfg, Server: server}, nil
}

func resolveServer(cfg *config.Config, override string, requireLogin bool) (string, error) {
	raw := cfg.Server
	if override != "" {
		raw = override
	}
	if raw == "" {
		if requireLogin {
			return "", ErrNotLoggedIn
		}
		var err error
		if raw, err = ui.Prompt("Server URL", "", false, ui.Required("server URL")); err != nil {
			return "", err
		}
	}
	return config.NormalizeServer(raw)
}

// httpClient enforces TLS 1.2+ and never follows redirects, which could
// downgrade to http or send the bearer token to another host.
func httpClient() *http.Client {
	return &http.Client{
		Timeout: requestTimeout,
		Transport: &http.Transport{
			Proxy:               http.ProxyFromEnvironment,
			TLSClientConfig:     &tls.Config{MinVersion: tls.VersionTLS12},
			TLSHandshakeTimeout: 10 * time.Second,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}
