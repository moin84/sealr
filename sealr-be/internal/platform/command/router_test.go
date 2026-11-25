package command

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"strings"
	"testing"
)

func newTestRouter() (*Router, *bytes.Buffer) {
	var stdout, stderr bytes.Buffer
	return NewRouter("sealr", "1.2.3", IO{Stdout: &stdout, Stderr: &stderr}), &stdout
}

func noop(context.Context) error { return nil }

func TestRouterParsesFlagsAndDispatches(t *testing.T) {
	r, _ := newTestRouter()
	var got string
	r.Register(Command{
		Name:  "greet",
		Flags: func(fs *flag.FlagSet) { fs.StringVar(&got, "name", "", "") },
		Run:   noop,
	})
	if err := r.Run(context.Background(), []string{"greet", "--name", "x"}); err != nil || got != "x" {
		t.Fatalf("err=%v got=%q", err, got)
	}
}

func TestRouterReturnsUsageErrors(t *testing.T) {
	r, _ := newTestRouter()
	r.Register(Command{Name: "noop", Run: noop})
	for _, args := range [][]string{nil, {"nope"}, {"noop", "extra"}, {"noop", "--bad-flag"}} {
		if err := r.Run(context.Background(), args); !errors.Is(err, ErrUsage) {
			t.Errorf("Run(%q) = %v, want ErrUsage", args, err)
		}
	}
}

func TestRouterRunsDatabaseHookOnlyWhenNeeded(t *testing.T) {
	r, _ := newTestRouter()
	var calls []string
	record := func(name string) func(context.Context) error {
		return func(context.Context) error { calls = append(calls, name); return nil }
	}
	r.BeforeDatabase(record("hook"))
	r.Register(
		Command{Name: "db", NeedsDatabase: true, Run: record("db")},
		Command{Name: "nodb", Run: record("nodb")},
	)
	_ = r.Run(context.Background(), []string{"nodb"})
	_ = r.Run(context.Background(), []string{"db"})
	_ = r.Run(context.Background(), []string{"db", "-h"}) // help must not touch the database
	if got := strings.Join(calls, ","); got != "nodb,hook,db" {
		t.Fatalf("calls = %s", got)
	}
}

func TestRouterPrintsVersionAndHelp(t *testing.T) {
	r, stdout := newTestRouter()
	r.Register(Command{Name: "noop", Summary: "does nothing", Run: noop})
	_ = r.Run(context.Background(), []string{"version"})
	_ = r.Run(context.Background(), []string{"help"})
	if !strings.Contains(stdout.String(), "1.2.3") || !strings.Contains(stdout.String(), "does nothing") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRegisterPanicsOnDuplicate(t *testing.T) {
	r, _ := newTestRouter()
	r.Register(Command{Name: "x", Run: noop})
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	r.Register(Command{Name: "x", Run: noop})
}
