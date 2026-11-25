//go:build integration

// End-to-end tests against a real Postgres. Run with:
//
//	SEALR_TEST_DATABASE_URL=postgres://... go test -tags integration ./internal/app/
//
// The database is wiped, so point it at a throwaway instance (see `make test-integration`).
package app

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"sealr/internal/platform/command"
	"sealr/internal/platform/config"
	"sealr/internal/platform/terminal"
)

type harness struct {
	t   *testing.T
	cfg config.Config
	dir string
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	url := os.Getenv("SEALR_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("SEALR_TEST_DATABASE_URL not set")
	}
	conn, err := pgx.Connect(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())
	if _, err := conn.Exec(context.Background(), `
		DROP SCHEMA IF EXISTS audit, keyring, identity CASCADE;
		DROP TABLE IF EXISTS public.schema_migrations;`); err != nil {
		t.Fatal(err)
	}
	return &harness{t: t, cfg: config.Config{DatabaseURL: url}, dir: t.TempDir()}
}

// run executes the CLI with stdin and returns exit code and combined output.
func (h *harness) run(stdin string, args ...string) (int, string) {
	var out bytes.Buffer
	stdio := command.IO{Stdout: &out, Stderr: &out, Terminal: terminal.New(strings.NewReader(stdin), &out)}
	code := Run(context.Background(), args, "test", h.cfg, stdio)
	return code, out.String()
}

func (h *harness) query(sql string, dest ...any) {
	h.t.Helper()
	conn, err := pgx.Connect(context.Background(), h.cfg.DatabaseURL)
	if err != nil {
		h.t.Fatal(err)
	}
	defer conn.Close(context.Background())
	if err := conn.QueryRow(context.Background(), sql).Scan(dest...); err != nil {
		h.t.Fatalf("%s: %v", sql, err)
	}
}

func exists(path string) bool { _, err := os.Stat(path); return err == nil }

func TestSuperAdminLifecycle(t *testing.T) {
	h := newHarness(t)
	key := filepath.Join(h.dir, "master.key")
	backup := filepath.Join(h.dir, "backup.key")

	// Generate the master key and keep a copy, as an operator would.
	if code, out := h.run("", "keygen", "--out", key); code != ExitOK {
		t.Fatalf("keygen: %d %s", code, out)
	}
	raw, _ := os.ReadFile(key)
	os.WriteFile(backup, raw, 0o600)
	restoreKey := func() { os.WriteFile(key, raw, 0o600) }

	// Create.
	code, out := h.run("first-password-1\n", "superadmin", "--master-key-file", key,
		"--email", "Admin@Example.com", "--password-stdin", "--yes")
	if code != ExitOK || !strings.Contains(out, "Super admin created: admin@example.com") {
		t.Fatalf("create: %d %s", code, out)
	}
	if exists(key) {
		t.Fatal("master key file not deleted after create")
	}

	// Non-interactive re-run without --yes is refused.
	restoreKey()
	if code, out := h.run("", "superadmin", "--master-key-file", key); code != ExitUsage {
		t.Fatalf("re-run without --yes: %d %s", code, out)
	}

	// Wrong master key: rejected, nothing changed, file kept for the operator.
	wrong := filepath.Join(h.dir, "wrong.key")
	h.run("", "keygen", "--out", wrong)
	code, out = h.run("", "superadmin", "--master-key-file", wrong, "--email", "evil@example.com", "--yes")
	if code != ExitError || !strings.Contains(out, "master key does not match") || !exists(wrong) {
		t.Fatalf("wrong key: %d %s", code, out)
	}

	// Reusing the current password is rejected.
	code, out = h.run("first-password-1\n", "superadmin", "--master-key-file", key, "--password-stdin", "--yes")
	if code != ExitError || !strings.Contains(out, "must differ") {
		t.Fatalf("same password: %d %s", code, out)
	}

	// Update email and password.
	code, out = h.run("second-password-2\n", "superadmin", "--master-key-file", key,
		"--email", "root@example.org", "--password-stdin", "--yes")
	if code != ExitOK || !strings.Contains(out, "updated (email, password)") || exists(key) {
		t.Fatalf("update: %d %s", code, out)
	}

	var email string
	h.query(`SELECT email FROM identity.users WHERE is_super_admin`, &email)
	if email != "root@example.org" {
		t.Fatalf("email = %q", email)
	}
	var events int
	h.query(`SELECT count(*) FROM audit.events`, &events)
	if events != 2 {
		t.Fatalf("audit events = %d, want 2", events)
	}
	var wrapped int
	h.query(`SELECT length(wrapped_root_key) FROM keyring.root_key`, &wrapped)
	if wrapped != 12+32+16 { // nonce + root key + GCM tag
		t.Fatalf("wrapped root key length = %d", wrapped)
	}

	// Audit log is append-only at the database level.
	conn, _ := pgx.Connect(context.Background(), h.cfg.DatabaseURL)
	defer conn.Close(context.Background())
	if _, err := conn.Exec(context.Background(), `DELETE FROM audit.events`); err == nil {
		t.Fatal("audit events could be deleted")
	}

	// Migrations are idempotent.
	if code, out := h.run("", "migrate"); code != ExitOK || !strings.Contains(out, "up to date") {
		t.Fatalf("migrate: %d %s", code, out)
	}
}

func TestMissingDatabaseURL(t *testing.T) {
	var out bytes.Buffer
	stdio := command.IO{Stdout: &out, Stderr: &out, Terminal: terminal.New(strings.NewReader(""), &out)}
	if code := Run(context.Background(), []string{"migrate"}, "test", config.Config{}, stdio); code != ExitError ||
		!strings.Contains(out.String(), config.EnvDatabaseURL) {
		t.Fatalf("%d %s", code, out.String())
	}
}
