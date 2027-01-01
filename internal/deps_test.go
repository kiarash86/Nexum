package internal_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const modulePrefix = "github.com/kiarash86/Nexum/"

var allowedImports = map[string][]string{
	"cmd/minigit":       {"internal/cli"},
	"internal/object":   {},
	"internal/store":    {"internal/object"},
	"internal/index":    {"internal/object"},
	"internal/refs":     {"internal/object"},
	"internal/worktree": {"internal/object"},
	"internal/repo":     {"internal/object", "internal/store", "internal/index", "internal/refs", "internal/worktree"},
	"internal/graph":    {"internal/object"},
	"internal/diff":     {"internal/object"},
	"internal/merge":    {"internal/object"},
	"internal/ops":      {"internal/repo", "internal/graph", "internal/merge", "internal/diff", "internal/object"},
	"internal/cli":      {"internal/ops"},
	"internal/testkit":  {"internal/cli", "internal/object"},
}

func TestPackageDependencies(t *testing.T) {
	const root = ".."
	fset := token.NewFileSet()

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && (d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		dir, err := filepath.Rel(root, filepath.Dir(path))
		if err != nil {
			return err
		}
		pkg := filepath.ToSlash(dir)
		allowed, known := allowedImports[pkg]
		if !known {
			t.Errorf("%s: package %q has no dependency rule; add it to allowedImports", path, pkg)
			return nil
		}

		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			imported, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if local, ok := strings.CutPrefix(imported, modulePrefix); ok {
				if !slices.Contains(allowed, local) {
					t.Errorf("%s: %s must not import %s", path, pkg, local)
				}
				continue
			}
			first, _, _ := strings.Cut(imported, "/")
			if strings.Contains(first, ".") {
				t.Errorf("%s: third-party import %s (standard library only)", path, imported)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
