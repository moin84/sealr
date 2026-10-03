package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/moin84/sealr/backend/api"
	"github.com/moin84/sealr/backend/internal/app"
	"github.com/moin84/sealr/backend/internal/config"
	"github.com/moin84/sealr/backend/internal/crypto"
	"github.com/moin84/sealr/backend/internal/store"
)

const setupCode = "test-super-admin-code-1234"

var (
	adminDSN string
	dbSeq    atomic.Int32
	cli      = api.Cli
)

// TestMain starts one Postgres container; each test gets its own database.
func TestMain(m *testing.M) {
	ctx := context.Background()
	ctr, err := tcpostgres.Run(ctx, "postgres:17-alpine",
		tcpostgres.WithDatabase("sealr"), tcpostgres.WithUsername("sealr"), tcpostgres.WithPassword("sealr"),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, "starting postgres (is Docker running?):", err)
		os.Exit(1)
	}
	if adminDSN, err = ctr.ConnectionString(ctx, "sslmode=disable"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	_ = ctr.Terminate(ctx)
	os.Exit(code)
}

type env struct {
	t    *testing.T
	pool *pgxpool.Pool
	url  string
}

// newEnv creates a fresh, migrated database and starts the full app on it.
func newEnv(t *testing.T, opts ...func(*config.Config)) *env {
	t.Helper()
	ctx := context.Background()
	pool := freshDB(t, ctx)
	m, err := store.NewMigrator(pool)
	require.NoError(t, err)
	_, err = m.Up(ctx)
	require.NoError(t, err)
	require.NoError(t, m.Close())

	mk, _ := crypto.GenerateMasterKey()
	keys, err := crypto.NewKeyring(mk)
	require.NoError(t, err)
	cfg := config.Default()
	cfg.SuperAdminCode, cfg.CookieSecure = setupCode, false
	cfg.WebSessionTTL, cfg.CLISessionTTL, cfg.InviteTTL = time.Hour, time.Hour, time.Hour
	for _, o := range opts {
		o(&cfg)
	}
	a, err := app.New(ctx, &cfg, pool, keys, slog.New(slog.NewTextHandler(io.Discard, nil)))
	require.NoError(t, err)
	ts := httptest.NewServer(a.Handler)
	t.Cleanup(ts.Close)
	return &env{t: t, pool: pool, url: ts.URL}
}

func freshDB(t *testing.T, ctx context.Context) *pgxpool.Pool {
	name := fmt.Sprintf("t%d_%d", time.Now().UnixNano()%1e6, dbSeq.Add(1))
	admin, err := pgx.Connect(ctx, adminDSN)
	require.NoError(t, err)
	_, err = admin.Exec(ctx, "CREATE DATABASE "+name)
	require.NoError(t, err)
	require.NoError(t, admin.Close(ctx))
	pool, err := pgxpool.New(ctx, strings.Replace(adminDSN, "/sealr?", "/"+name+"?", 1))
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	return pool
}

// client returns an API client using a CLI bearer token (empty = anonymous).
func (e *env) client(token string) *api.ClientWithResponses {
	c, err := api.NewClientWithResponses(e.url, api.WithRequestEditorFn(func(_ context.Context, r *http.Request) error {
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		return nil
	}))
	require.NoError(e.t, err)
	return c
}

func (e *env) setup() (*api.ClientWithResponses, api.User) {
	resp, err := e.client("").SetupWithResponse(context.Background(), api.SetupRequest{
		Code: setupCode, Name: "Root Admin", Email: "root@example.com", Password: "super-secret-password",
		OrganizationName: "Acme", Client: &cli,
	})
	require.NoError(e.t, err)
	require.Equal(e.t, http.StatusCreated, resp.StatusCode(), string(resp.Body))
	return e.client(*resp.JSON201.Token), resp.JSON201.User
}

// invite creates an invitation as `as` and accepts it.
func (e *env) invite(as *api.ClientWithResponses, email, name string, grants ...api.InvitationGrant) (*api.ClientWithResponses, api.User) {
	ctx := context.Background()
	inv, err := as.CreateInvitationWithResponse(ctx, api.CreateInvitationRequest{Email: api.Email(email), Grants: &grants})
	require.NoError(e.t, err)
	require.Equal(e.t, http.StatusCreated, inv.StatusCode(), string(inv.Body))
	acc, err := e.client("").AcceptInvitationWithResponse(ctx, api.AcceptInvitationRequest{
		Code: inv.JSON201.Code, Name: name, Password: "member-password-123", Client: &cli,
	})
	require.NoError(e.t, err)
	require.Equal(e.t, http.StatusCreated, acc.StatusCode(), string(acc.Body))
	return e.client(*acc.JSON201.Token), acc.JSON201.User
}

func errMsg(body []byte) string {
	var e api.Error
	_ = json.Unmarshal(body, &e)
	return e.Error
}

func ptr[T any](v T) *T { return &v }

func set(k, v string) api.Change { return api.Change{Key: k, Op: api.Set, Value: &v} }
func del(k string) api.Change    { return api.Change{Key: k, Op: api.Delete} }

func grant(slug string, r api.Role) api.InvitationGrant {
	return api.InvitationGrant{ProjectSlug: slug, Role: r}
}
