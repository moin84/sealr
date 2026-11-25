package architecture

import (
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const (
	root       = "sealr"
	appPkg     = root + "/internal/app"
	platform   = root + "/internal/platform"
	modulesDir = root + "/internal/modules/"
)

// Layers inside a module, and the in-module layers each may import.
var allowedLayerDeps = map[string][]string{
	"domain":         {"domain"},
	"application":    {"domain", "application"},
	"infrastructure": {"domain", "application", "infrastructure"},
	"transport":      {"domain", "application", "transport"},
}

// Third-party packages a layer must never import directly.
var forbiddenExternal = map[string][]string{
	"domain":      {"github.com/jackc/pgx"},
	"application": {"github.com/jackc/pgx"},
	"transport":   {"github.com/jackc/pgx"},
}

type pkg struct {
	path    string
	name    string
	imports []string
}

func loadPackages(t *testing.T) []pkg {
	t.Helper()
	out, err := exec.Command("go", "list", "-f", `{{.ImportPath}}|{{.Name}}|{{join .Imports ","}}`, root+"/...").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	var pkgs []pkg
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		fields := strings.SplitN(line, "|", 3)
		path, name, imports := fields[0], fields[1], fields[2]
		p := pkg{path: path, name: name}
		if imports != "" {
			p.imports = strings.Split(imports, ",")
		}
		pkgs = append(pkgs, p)
	}
	return pkgs
}

// moduleOf returns the module name and in-module layer of a package path.
// The layer is "" for the module's public package.
func moduleOf(path string) (module, layer string, ok bool) {
	rest, ok := strings.CutPrefix(path, modulesDir)
	if !ok {
		return "", "", false
	}
	parts := strings.Split(rest, "/")
	module = parts[0]
	if len(parts) >= 3 && parts[1] == "internal" {
		layer = parts[2]
	}
	return module, layer, true
}

func TestPlatformDoesNotDependOnModulesOrApp(t *testing.T) {
	for _, p := range loadPackages(t) {
		if !strings.HasPrefix(p.path, platform) {
			continue
		}
		for _, imp := range p.imports {
			if strings.HasPrefix(imp, modulesDir) || imp == appPkg {
				t.Errorf("%s imports %s: platform must not know about modules", p.path, imp)
			}
		}
	}
}

func TestModulesDoNotDependOnApp(t *testing.T) {
	for _, p := range loadPackages(t) {
		if _, _, ok := moduleOf(p.path); !ok {
			continue
		}
		for _, imp := range p.imports {
			if imp == appPkg {
				t.Errorf("%s imports the composition root", p.path)
			}
		}
	}
}

func TestModulesUseOnlyEachOthersPublicAPI(t *testing.T) {
	for _, p := range loadPackages(t) {
		mod, layer, ok := moduleOf(p.path)
		if !ok {
			continue
		}
		for _, imp := range p.imports {
			other, _, ok := moduleOf(imp)
			if !ok || other == mod {
				continue
			}
			if imp != modulesDir+other {
				t.Errorf("%s imports %s: use module %q's public package only", p.path, imp, other)
			}
			if layer == "domain" {
				t.Errorf("%s imports module %q: the domain must be self-contained", p.path, other)
			}
		}
	}
}

func TestLayerDependencies(t *testing.T) {
	for _, p := range loadPackages(t) {
		mod, layer, ok := moduleOf(p.path)
		if !ok || layer == "" {
			continue
		}
		allowed, known := allowedLayerDeps[layer]
		if !known {
			t.Errorf("%s: unknown layer %q (want one of domain, application, infrastructure, transport)", p.path, layer)
			continue
		}
		for _, imp := range p.imports {
			if impMod, impLayer, ok := moduleOf(imp); ok && impMod == mod {
				if impLayer == "" {
					t.Errorf("%s imports its own module's public package (import cycle risk)", p.path)
				} else if !contains(allowed, impLayer) {
					t.Errorf("%s (%s) must not import %s (%s)", p.path, layer, imp, impLayer)
				}
			}
			if layer == "domain" && strings.HasPrefix(imp, root+"/") && !strings.HasPrefix(imp, modulesDir+mod+"/internal/domain") {
				t.Errorf("%s (domain) imports %s: the domain may only use the standard library", p.path, imp)
			}
			for _, bad := range forbiddenExternal[layer] {
				if strings.HasPrefix(imp, bad) {
					t.Errorf("%s (%s) imports %s directly", p.path, layer, imp)
				}
			}
		}
	}
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

// --- file and folder layout -------------------------------------------------

const modulesFS = "../modules"

// Files allowed directly in a module's root (its public package).
var moduleRootFiles = map[string]bool{"doc.go": true, "api.go": true, "module.go": true}

// Allowed second-level folders per layer; nil means the layer is a single package.
var layerFolders = map[string]map[string]bool{
	"domain":         nil,
	"application":    nil,
	"infrastructure": {"postgres": true, "argon2": true, "keyfile": true},
	"transport":      {"cli": true, "http": true},
}

var snakeCaseGoFile = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*\.go$`)

func TestModuleLayout(t *testing.T) {
	modules, err := os.ReadDir(modulesFS)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range modules {
		if !m.IsDir() {
			t.Errorf("unexpected file %s in internal/modules", m.Name())
			continue
		}
		root := filepath.Join(modulesFS, m.Name())
		entries, _ := os.ReadDir(root)
		has := map[string]bool{}
		for _, e := range entries {
			has[e.Name()] = true
			switch {
			case e.IsDir() && e.Name() == "internal":
			case e.IsDir():
				t.Errorf("module %s: unexpected folder %q; code belongs under internal/<layer>", m.Name(), e.Name())
			case !moduleRootFiles[e.Name()] && !strings.HasSuffix(e.Name(), "_test.go"):
				t.Errorf("module %s: unexpected root file %q (allowed: doc.go, api.go, module.go)", m.Name(), e.Name())
			}
		}
		for _, required := range []string{"doc.go", "module.go"} {
			if !has[required] {
				t.Errorf("module %s: missing %s", m.Name(), required)
			}
		}

		layers, _ := os.ReadDir(filepath.Join(root, "internal"))
		for _, l := range layers {
			sub, known := layerFolders[l.Name()]
			if !known || !l.IsDir() {
				t.Errorf("module %s: unknown layer %q", m.Name(), l.Name())
				continue
			}
			if sub == nil {
				continue
			}
			adapters, _ := os.ReadDir(filepath.Join(root, "internal", l.Name()))
			for _, a := range adapters {
				if !a.IsDir() || !sub[a.Name()] {
					t.Errorf("module %s: %s/%s is not an allowed %s folder", m.Name(), l.Name(), a.Name(), l.Name())
				}
			}
		}
	}
}

func TestGoFileNamesAreSnakeCase(t *testing.T) {
	err := filepath.WalkDir("../..", func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "bin" || strings.HasPrefix(d.Name(), ".")) && p != "../.." {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(p, ".go") && !snakeCaseGoFile.MatchString(d.Name()) {
			t.Errorf("%s: Go file names must be lower snake_case", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestPackageNameMatchesFolder(t *testing.T) {
	for _, p := range loadPackages(t) {
		if p.name != "main" && p.name != path.Base(p.path) {
			t.Errorf("%s: package %q should be named after its folder %q", p.path, p.name, path.Base(p.path))
		}
	}
}
