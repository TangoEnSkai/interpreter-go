// Package examples checks the example programs.
package examples

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TangoEnSkai/interpreter-go/internal/check"
	"github.com/TangoEnSkai/interpreter-go/internal/evaluator"
	"github.com/TangoEnSkai/interpreter-go/internal/object"
	"github.com/TangoEnSkai/interpreter-go/internal/parser"
)

// Every example must print exactly what the .expected file next to it contains.
func TestExamples(t *testing.T) {
	files, err := filepath.Glob("*.gopher")
	if err != nil || len(files) == 0 {
		t.Fatalf("no examples found (error: %v)", err)
	}
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		t.Run(file, func(t *testing.T) {
			if !strings.Contains(string(readme), "]("+file+")") {
				t.Error("README.md does not mention this example")
			}
			src, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(strings.TrimSuffix(file, ".gopher") + ".expected")
			if err != nil {
				t.Fatal(err)
			}
			program, err := parser.Parse(string(src))
			if err != nil {
				t.Fatal(err)
			}
			for _, id := range check.Undefined(program, evaluator.IsBuiltin) {
				t.Errorf("%s: undefined name %s", id.Pos(), id.Name)
			}
			var out strings.Builder
			if _, err := evaluator.New(&out).Run(program, object.NewEnvironment(nil)); err != nil {
				t.Fatal(err)
			}
			if out.String() != string(want) {
				t.Errorf("got:\n%s\nwant:\n%s", out.String(), want)
			}
		})
	}
}
