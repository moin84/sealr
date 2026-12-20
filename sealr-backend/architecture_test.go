package backend_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Modules meet through consumer-owned interfaces wired in app. A module must
// never reach into the HTTP layer or call another module's implementation.
func TestModuleBoundaries(t *testing.T) {
	const prefix = "sealr/backend/internal/modules/"
	owners := map[string]string{
		"principals": "identity", "requests": "authentication", "events": "revisions", "audit_log": "audit",
		"web_users": "accounts", "web_sessions": "accounts",
		"web_projects": "workspace", "web_members": "workspace", "web_invitations": "workspace", "web_key_requests": "workspace",
	}
	tables := regexp.MustCompile("(?i)\\b(?:from|join|references|into|update|table(?: if not exists)?|on) +(principals|requests|events|audit_log|web_users|web_sessions|web_projects|web_members|web_invitations|web_key_requests)\\b")
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		if !strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, ".sql") {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		location := filepath.ToSlash(path)
		globalTransition := location == "internal/platform/database/001_opaque_identity_reset.sql"
		module := ""
		if rest, ok := strings.CutPrefix(location, "internal/modules/"); ok {
			module, _, _ = strings.Cut(rest, "/")
		}
		for _, m := range tables.FindAllStringSubmatch(string(source), -1) {
			if owners[strings.ToLower(m[1])] != module && !globalTransition {
				t.Errorf("%s accesses %s outside its owner", path, m[1])
			}
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, source, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range file.Imports {
			dep, _ := strconv.Unquote(imp.Path.Value)
			switch {
			case strings.HasPrefix(location, "protocol/") && strings.HasPrefix(dep, "sealr/") && !strings.HasPrefix(dep, "sealr/backend/protocol/"):
				t.Errorf("%s imports implementation %s", path, dep)
			case strings.HasPrefix(dep, "sealr/frontend"):
				t.Errorf("%s imports frontend", path)
			case strings.HasPrefix(dep, "sealr/cli"):
				t.Errorf("%s imports CLI", path)
			case module != "" && strings.HasPrefix(dep, prefix) && !strings.HasPrefix(dep, prefix+module+"/"):
				t.Errorf("%s depends on sibling module %s", path, dep)
			case module == "" && strings.HasPrefix(dep, prefix) && !strings.HasSuffix(dep, "/api"):
				t.Errorf("%s must use the module API, got %s", path, dep)
			case strings.Contains(location, "/internal/domain/") &&
				(dep == "database/sql" || strings.HasPrefix(dep, "sealr/backend/internal/platform/") ||
					strings.HasPrefix(dep, prefix+module+"/") && !strings.Contains(dep, "/internal/domain")):
				t.Errorf("%s depends on an outer layer %s", path, dep)
			case module != "" && (dep == "net/http" || strings.HasPrefix(dep, "sealr/backend/internal/transport")):
				t.Errorf("%s imports presentation dependency %s", path, dep)
			case strings.HasPrefix(location, "internal/transport/") && (dep == "database/sql" || strings.HasPrefix(dep, "sealr/backend/internal/platform/database")):
				t.Errorf("%s bypasses application services", path)
			case strings.HasPrefix(location, "internal/platform/") && strings.HasPrefix(dep, prefix):
				t.Errorf("%s depends on business module %s", path, dep)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
