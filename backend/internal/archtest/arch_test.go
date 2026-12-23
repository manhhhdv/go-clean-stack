// Package archtest fails the build when a layer imports something it must not.
package archtest

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// allowed lists, for each layer under internal/, the other layers it may import
// and whether it may import third-party modules. Every layer may import itself
// and the standard library.
var allowed = map[string]struct {
	layers     []string
	thirdParty bool
}{
	"domain":  {},
	"usecase": {layers: []string{"domain"}},
	"adapter": {layers: []string{"domain", "usecase"}, thirdParty: true},
	"config":  {},
}

// infrastructure lists standard library packages that tie code to a transport
// or a database, which only adapters may do.
var infrastructure = []string{"database/sql", "net/http"}

func TestLayerImports(t *testing.T) {
	root := filepath.Join("..", "..")
	module := moduleName(t, filepath.Join(root, "go.mod"))
	internal := filepath.Join(root, "internal")
	checked := 0

	err := filepath.WalkDir(internal, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(internal, file)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		checked++
		for _, imp := range parsed.Imports {
			if reason := violation(module, rel, strings.Trim(imp.Path.Value, `"`)); reason != "" {
				t.Errorf("internal/%s: %s", rel, reason)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked == 0 {
		t.Fatal("no files checked")
	}
}

func TestViolation(t *testing.T) {
	tests := []struct {
		file, imported string
		wantViolation  bool
	}{
		{"domain/task/task.go", "time", false},
		{"domain/task/task.go", "example.com/m/internal/usecase/tasks", true},
		{"domain/task/task.go", "github.com/google/uuid", true},
		{"domain/task/task.go", "net/http", true},
		{"adapter/httpapi/handler.go", "net/http", false},
		{"usecase/tasks/service.go", "example.com/m/internal/domain/task", false},
		{"usecase/tasks/service.go", "example.com/m/internal/adapter/postgres", true},
		{"usecase/tasks/service.go", "github.com/jackc/pgx/v5", true},
		{"adapter/postgres/repo.go", "example.com/m/internal/usecase/tasks", false},
		{"adapter/postgres/repo.go", "github.com/jackc/pgx/v5", false},
		{"adapter/postgres/repo.go", "example.com/m/internal/adapter/httpapi", true},
		{"adapter/postgres/repo.go", "example.com/m/internal/config", true},
		{"newlayer/x.go", "time", true},
	}
	for _, tt := range tests {
		if got := violation("example.com/m", tt.file, tt.imported); (got != "") != tt.wantViolation {
			t.Errorf("%s importing %s: got %q", tt.file, tt.imported, got)
		}
	}
}

// violation explains why file (relative to internal/) must not import imported,
// or returns "" when it may.
func violation(module, file, imported string) string {
	layer, _, _ := strings.Cut(file, "/")
	rule, known := allowed[layer]
	if !known {
		return "layer " + layer + " has no rule in internal/archtest"
	}
	if inner, ok := strings.CutPrefix(imported, module+"/internal/"); ok {
		target, _, _ := strings.Cut(inner, "/")
		if target == layer {
			// Adapters are independent of one another.
			if layer == "adapter" && strings.Split(inner, "/")[1] != strings.Split(file, "/")[1] {
				return "one adapter must not import another: " + imported
			}
			return ""
		}
		if slices.Contains(rule.layers, target) {
			return ""
		}
		return layer + " must not import " + target
	}
	if layer != "adapter" && slices.Contains(infrastructure, imported) {
		return layer + " must not import " + imported
	}
	// Standard library paths have no dot in their first element.
	first, _, _ := strings.Cut(imported, "/")
	if strings.Contains(first, ".") && !rule.thirdParty {
		return layer + " must not import third-party package " + imported
	}
	return ""
}

func moduleName(t *testing.T, file string) string {
	t.Helper()
	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(content)) {
		if name, ok := strings.CutPrefix(line, "module "); ok {
			return strings.TrimSpace(name)
		}
	}
	t.Fatal("go.mod has no module line")
	return ""
}
