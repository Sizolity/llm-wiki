package wiki_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const repoRoot = ".."

var packageRules = map[string][]string{
	"internal/paths":    nil,
	"internal/validate": nil,
	"internal/core":     {"karo/internal/paths", "karo/internal/validate"},
	"internal/parse":    {"github.com/yuin/goldmark", "karo/internal/paths", "karo/internal/validate"},
	"internal/resolve":  {"karo/internal/core", "karo/internal/parse", "karo/internal/paths"},
	"internal/assemble": {"karo/internal/core", "karo/internal/resolve"},
	"internal/osfs":     {"karo/internal/paths"},
	"internal/git":      {"karo/internal/osfs", "karo/internal/paths"},
	"wiki":              {"karo/internal/core", "karo/internal/parse", "karo/internal/resolve", "karo/internal/assemble"},
}

// TestPackageDependencies enforces the one-way dependency contract:
// product code imports wiki only, internal packages depend only on layers
// below them, and infrastructure adapters stay independent of domain packages.
func TestPackageDependencies(t *testing.T) {
	const module = "karo/"
	for pkg, canImport := range packageRules {
		for _, imp := range productionImports(t, pkg) {
			if isStd(imp) || allowedImport(pkg, imp, canImport) {
				continue
			}
			t.Errorf("%s imports forbidden package %q", pkg, imp)
		}
	}
	if _, err := os.Stat(filepath.Join(repoRoot, "internal", "wiki")); err == nil {
		t.Error("internal/wiki must not exist; wiki is the public product-facing package")
	}
	for pkg, canImport := range packageRules {
		for _, dep := range canImport {
			rel, ok := strings.CutPrefix(dep, module)
			if !ok {
				continue
			}
			if _, err := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(rel))); err != nil {
				t.Errorf("rule for %s names missing package %q: %v", pkg, dep, err)
			}
		}
	}
}

// TestLowLevelBoundaries keeps OS file access, filesystem paths, path policy
// and git process execution each inside one module.
func TestLowLevelBoundaries(t *testing.T) {
	exclusive := map[string]string{
		"os":            "internal/osfs",
		"io/fs":         "internal/osfs",
		"path/filepath": "internal/osfs",
		"os/exec":       "internal/git",
		"path":          "internal/paths",
	}
	for pkg := range packageRules {
		for _, imp := range productionImports(t, pkg) {
			owner, restricted := exclusive[imp]
			if restricted && pkg != owner {
				t.Errorf("%s imports %q; only %s may import it", pkg, imp, owner)
			}
		}
	}
}

func productionImports(t *testing.T, pkg string) []string {
	t.Helper()
	dir := filepath.Join(repoRoot, filepath.FromSlash(pkg))
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	var imports []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, entry.Name()), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse %s/%s: %v", pkg, entry.Name(), err)
		}
		for _, spec := range file.Imports {
			imports = append(imports, strings.Trim(spec.Path.Value, `"`))
		}
	}
	return imports
}

func allowedImport(pkg, imp string, canImport []string) bool {
	if pkg == "internal/parse" && (imp == "github.com/yuin/goldmark" || strings.HasPrefix(imp, "github.com/yuin/goldmark/")) {
		return true
	}
	return slices.Contains(canImport, imp)
}

func isStd(imp string) bool {
	first, _, _ := strings.Cut(imp, "/")
	return !strings.Contains(first, ".")
}
