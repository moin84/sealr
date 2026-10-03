package httpapi_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/moin84/sealr/backend/api"
	"github.com/moin84/sealr/backend/internal/config"
)

func TestWebCookieSessionAndCSRF(t *testing.T) {
	e := newEnv(t)
	e.setup()
	res, err := http.Post(e.url+"/api/v1/auth/login", "application/json",
		strings.NewReader(`{"email":"root@example.com","password":"super-secret-password"}`))
	require.NoError(t, err)
	res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Equal(t, "no-store", res.Header.Get("Cache-Control"))
	require.NotEmpty(t, res.Header.Get("Content-Security-Policy"))

	var cookie *http.Cookie
	for _, c := range res.Cookies() {
		if c.Name == "sealr_session" {
			cookie = c
		}
	}
	require.NotNil(t, cookie)
	require.True(t, cookie.HttpOnly)
	require.Equal(t, http.SameSiteStrictMode, cookie.SameSite)

	send := func(crossOrigin bool) int {
		req, _ := http.NewRequest(http.MethodPost, e.url+"/api/v1/projects", bytes.NewBufferString(`{"name":"X"}`))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(cookie)
		if crossOrigin {
			req.Header.Set("Origin", "https://evil.example")
			req.Header.Set("Sec-Fetch-Site", "cross-site")
		}
		res, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		res.Body.Close()
		return res.StatusCode
	}
	require.Equal(t, http.StatusForbidden, send(true))
	require.Equal(t, http.StatusCreated, send(false))
}

// Behind a trusted proxy each attempt has its own IP, so the per-IP limit
// never triggers and the per-account lockout is what's tested.
func TestLoginLockout(t *testing.T) {
	e := newEnv(t, func(c *config.Config) { c.TrustProxy = true })
	e.setup()
	ctx := context.Background()
	attempt := func(i int, password string) int {
		r, err := e.client("").LoginWithResponse(ctx, api.LoginRequest{Email: "root@example.com", Password: password},
			func(_ context.Context, req *http.Request) error {
				req.Header.Set("X-Forwarded-For", fmt.Sprintf("10.0.0.%d", i))
				return nil
			})
		require.NoError(t, err)
		return r.StatusCode()
	}
	for i := 0; i < 10; i++ {
		require.Equal(t, http.StatusUnauthorized, attempt(i, "wrong"))
	}
	require.Equal(t, http.StatusTooManyRequests, attempt(100, "super-secret-password"))
}

func TestIPRateLimit(t *testing.T) {
	e := newEnv(t)
	e.setup()
	limited := 0
	for i := 0; i < 12; i++ {
		r, err := e.client("").LoginWithResponse(context.Background(), api.LoginRequest{Email: "nobody@example.com", Password: "x"})
		require.NoError(t, err)
		if r.StatusCode() == http.StatusTooManyRequests {
			limited++
		}
	}
	require.Positive(t, limited)
}
