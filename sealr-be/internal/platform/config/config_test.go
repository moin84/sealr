package config

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func source(env map[string]string, files map[string]string) Source {
	return Source{
		Getenv: func(k string) string { return env[k] },
		ReadFile: func(p string) ([]byte, error) {
			if v, ok := files[p]; ok {
				return []byte(v), nil
			}
			return nil, os.ErrNotExist
		},
	}
}

func TestLoadBuildsURLFromParts(t *testing.T) {
	cfg, err := Load(source(map[string]string{
		EnvDBHost: "db", EnvDBUser: "sealr", EnvDBPassword: "p@ss:w/rd#1", EnvDBName: "sealr",
		EnvDBSSLMode: "disable", EnvMasterKeyFile: "/run/mk",
	}, nil))
	if err != nil {
		t.Fatal(err)
	}
	want := "postgres://sealr:p%40ss%3Aw%2Frd%231@db:5432/sealr?sslmode=disable"
	if cfg.DatabaseURL != want || cfg.MasterKeyFile != "/run/mk" {
		t.Fatalf("got %+v\nwant URL %s", cfg, want)
	}
}

func TestLoadDefaultsPerEnvironment(t *testing.T) {
	cases := map[string]struct {
		env     string
		wantEnv Environment
		wantSSL string
	}{
		"unset is production": {"", Production, "sslmode=require"},
		"prod alias":          {"prod", Production, "sslmode=require"},
		"development":         {"development", Development, "sslmode=disable"},
		"dev alias":           {"DEV", Development, "sslmode=disable"},
	}
	for name, tc := range cases {
		cfg, err := Load(source(map[string]string{EnvAppEnv: tc.env, EnvDBHost: "db", EnvDBUser: "u", EnvDBName: "n"}, nil))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if cfg.Env != tc.wantEnv || !strings.Contains(cfg.DatabaseURL, ":5432/") || !strings.HasSuffix(cfg.DatabaseURL, tc.wantSSL) {
			t.Errorf("%s: got env=%s url=%s", name, cfg.Env, cfg.DatabaseURL)
		}
	}
}

func TestLoadDatabaseURLTakesPrecedence(t *testing.T) {
	cfg, err := Load(source(map[string]string{EnvDatabaseURL: "postgres://x/y", EnvDBHost: "ignored"}, nil))
	if err != nil || cfg.DatabaseURL != "postgres://x/y" {
		t.Fatalf("got %q, %v", cfg.DatabaseURL, err)
	}
}

func TestLoadPasswordFile(t *testing.T) {
	cfg, err := Load(source(
		map[string]string{EnvDBHost: "db", EnvDBUser: "u", EnvDBName: "n", EnvDBPasswordFile: "/run/secrets/pw"},
		map[string]string{"/run/secrets/pw": "from-file\n"},
	))
	if err != nil || !strings.Contains(cfg.DatabaseURL, "u:from-file@") {
		t.Fatalf("got %q, %v", cfg.DatabaseURL, err)
	}
}

func TestLoadNothingConfigured(t *testing.T) {
	cfg, err := Load(source(nil, nil))
	if err != nil || cfg.DatabaseURL != "" {
		t.Fatalf("got %q, %v", cfg.DatabaseURL, err)
	}
}

func TestLoadRejectsInvalid(t *testing.T) {
	cases := map[string]map[string]string{
		"missing parts": {EnvDBHost: "db"},
		"unknown env":   {EnvAppEnv: "staging"},
		"bad sslmode":   {EnvDBHost: "db", EnvDBUser: "u", EnvDBName: "n", EnvDBSSLMode: "nope"},
		"both passwords": {
			EnvDBHost: "db", EnvDBUser: "u", EnvDBName: "n", EnvDBPassword: "a", EnvDBPasswordFile: "/f",
		},
		"unreadable password file": {EnvDBHost: "db", EnvDBUser: "u", EnvDBName: "n", EnvDBPasswordFile: "/missing"},
	}
	for name, env := range cases {
		if _, err := Load(source(env, nil)); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: got %v, want ErrInvalid", name, err)
		}
	}
}
