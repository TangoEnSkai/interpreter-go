package evaluator

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/TangoEnSkai/interpreter-go/internal/check"
	"github.com/TangoEnSkai/interpreter-go/internal/object"
	"github.com/TangoEnSkai/interpreter-go/internal/parser"
)

// FuzzRun checks that no program can crash the evaluator, and that every
// failure is reported as an error with a position.
func FuzzRun(f *testing.F) {
	examples, err := filepath.Glob("../../examples/*.gopher")
	if err != nil {
		f.Fatal(err)
	}
	for _, file := range examples {
		src, err := os.ReadFile(file)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(string(src))
	}
	for _, src := range []string{
		`let f = fn(s) { f(s + s) }; f("a")`, "let f = fn(a) { f([a, a]) }; f(1)", "1 / 0 + 1 % 0",
		`first(rest(push([1], {1: str(len("é"))})))[1][0]`, "fn() { 1 + if (true) { return 2 } }()", "keys({null: 1})[0] == null",
	} {
		f.Add(src)
	}
	f.Fuzz(func(t *testing.T, src string) {
		program, err := parser.Parse(src)
		if err != nil {
			return
		}
		check.Undefined(program, IsBuiltin)
		e := New(io.Discard)
		e.MaxSteps = 1000
		value, err := e.Run(program, object.NewEnvironment(nil))
		if err != nil {
			var evalErr *Error
			if !errors.As(err, &evalErr) || evalErr.Pos.Line == 0 {
				t.Fatalf("Run(%q) returned an error without a position: %v", src, err)
			}
			return
		}
		object.Inspect(value)
	})
}
