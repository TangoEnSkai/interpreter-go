// Package docs checks the code in the documentation.
package docs

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/TangoEnSkai/interpreter-go/internal/ast"
	"github.com/TangoEnSkai/interpreter-go/internal/evaluator"
	"github.com/TangoEnSkai/interpreter-go/internal/object"
	"github.com/TangoEnSkai/interpreter-go/internal/parser"
)

var (
	codeBlock   = regexp.MustCompile("(?s)```gopher\n(.*?)```")
	expectation = regexp.MustCompile(`// (=>|error:) (.*)$`)
)

// TestExamples runs every gopher block. A comment "// => value" states the
// value of the statement on that line, and "// error: message" its error.
func TestExamples(t *testing.T) {
	for _, file := range []string{"../README.md", "language.md"} {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		blocks := codeBlock.FindAllStringSubmatch(string(text), -1)
		if len(blocks) == 0 {
			t.Errorf("%s: no examples found", file)
		}
		for i, block := range blocks {
			t.Run(fmt.Sprintf("%s/%d", file, i+1), func(t *testing.T) { check(t, block[1]) })
		}
	}
}

func check(t *testing.T, src string) {
	want := map[int]string{} // by line
	for i, line := range strings.Split(src, "\n") {
		if m := expectation.FindStringSubmatch(line); m != nil {
			want[i+1] = m[1] + " " + m[2]
		}
	}

	program, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("%v\n%s", err, src)
	}
	eval, env := evaluator.New(io.Discard), object.NewEnvironment(nil)
	for i, stmt := range program.Statements {
		value, err := eval.Run(&ast.Program{Statements: []ast.Statement{stmt}}, env)
		var got string
		if err != nil {
			_, msg, _ := strings.Cut(err.Error(), ": ") // drop the position
			got = "error: " + msg
		} else {
			got = "=> " + object.Inspect(value)
		}

		// The expectation is on one of the lines up to the next statement.
		end := strings.Count(src, "\n") + 1
		if i+1 < len(program.Statements) {
			end = max(stmt.Pos().Line, program.Statements[i+1].Pos().Line-1)
		}
		stated := false
		for line := stmt.Pos().Line; line <= end; line++ {
			if w, ok := want[line]; ok {
				stated = true
				delete(want, line)
				if got != w {
					t.Errorf("line %d: got %s, want %s", line, got, w)
				}
			}
		}
		if err != nil && !stated {
			t.Errorf("unexpected %s in %s", got, stmt)
		}
	}
	for line, w := range want {
		t.Errorf("line %d: no statement found for %s", line, w)
	}
}
