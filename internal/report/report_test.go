package report

import (
	"errors"
	"io"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/TangoEnSkai/interpreter-go/internal/evaluator"
	"github.com/TangoEnSkai/interpreter-go/internal/object"
	"github.com/TangoEnSkai/interpreter-go/internal/parser"
	"github.com/TangoEnSkai/interpreter-go/internal/token"
)

func run(src string) error {
	program, err := parser.Parse(src)
	if err != nil {
		return err
	}
	e := evaluator.New(io.Discard)
	e.MaxSteps = 1_000_000
	_, err = e.Run(program, object.NewEnvironment(nil))
	return err
}

func TestError(t *testing.T) {
	const down = "let f = fn(n) { if (n == 0) { 1 / 0 }; f(n - 1); 1 }\n"
	for _, tt := range []struct {
		name, src string
		want      []string
	}{
		{"syntax errors", "let 1\nlet x = 2\nlet 3", []string{
			"t:1:5: expected identifier, found 1",
			"    1 | let 1",
			"      |     ^",
			"t:3:5: expected identifier, found 3",
			"    3 | let 3",
			"      |     ^",
		}},
		{"hint", "x = 1", []string{
			"t:1:3: expected ; or a new line, found =",
			"    1 | x = 1",
			"      |   ^",
			"t: hint: to define a name, write let x = ...",
		}},
		{"end of the input", "let x =", []string{
			"t:1:8: expected an expression, found end of input",
			"    1 | let x =",
			"      |        ^",
		}},
		{"end of the input after the last line", "let x =\n", []string{
			"t:2:1: expected an expression, found end of input",
		}},
		{"runtime error outside of functions", "1 / 0", []string{
			"t:1:3: division by zero",
			"    1 | 1 / 0",
			"      |   ^",
		}},
		{"calls", "let f = fn(x) { 1 / x }\nlet g = fn(x) { f(x) + 1 }\nputs(g(1))\n\nputs(g(0))", []string{
			"t:1:19: division by zero",
			"    1 | let f = fn(x) { 1 / x }",
			"      |                   ^",
			"t:2:18: note: 'f' was called here",
			"t:5:7: note: 'g' was called here",
		}},
		{"call of an expression", "[fn() { 1 / 0 }][0]()", []string{
			"t:1:11: division by zero",
			"    1 | [fn() { 1 / 0 }][0]()",
			"      |           ^",
			"t:1:20: note: a function was called here",
		}},
		{"the longest list of calls that is shown completely", down + "f(10)", append(append([]string{
			"t:1:33: division by zero",
			"    1 | let f = fn(n) { if (n == 0) { 1 / 0 }; f(n - 1); 1 }",
			"      |                                 ^"},
			repeat(10, "t:1:41: note: 'f' was called here")...),
			"t:2:2: note: 'f' was called here")},
		{"deep recursion", down + "f(11)", append(append(append(append([]string{
			"t:1:33: division by zero",
			"    1 | let f = fn(n) { if (n == 0) { 1 / 0 }; f(n - 1); 1 }",
			"      |                                 ^"},
			repeat(5, "t:1:41: note: 'f' was called here")...),
			"t: note: 2 more calls"),
			repeat(4, "t:1:41: note: 'f' was called here")...),
			"t:2:2: note: 'f' was called here")},
		{"one tail call", "let f = fn() { 1 / 0 }\nlet g = fn() { f() }\ng()", []string{
			"t:1:18: division by zero",
			"    1 | let f = fn() { 1 / 0 }",
			"      |                  ^",
			"t:2:17: note: 'f' was called here",
			"t:3:2: note: 'g' was called here",
		}},
		{"two tail calls", "let f = fn() { 1 / 0 }\nlet g = fn() { f() }\nlet h = fn() { g() }\nh()", []string{
			"t:1:18: division by zero",
			"    1 | let f = fn() { 1 / 0 }",
			"      |                  ^",
			"t:2:17: note: 'f' was called here",
			"t: note: 1 more call",
			"t:4:2: note: 'h' was called here",
		}},
		{"many tail calls", "let f = fn(i) { if (i == 100) { 1 / 0 }; f(i + 1) }\n1 + f(0)", []string{
			"t:1:35: division by zero",
			"    1 | let f = fn(i) { if (i == 100) { 1 / 0 }; f(i + 1) }",
			"      |                                   ^",
			"t:1:43: note: 'f' was called here",
			"t: note: 99 more calls",
			"t:2:6: note: 'f' was called here",
		}},
		{"call in a return outside of functions", "let f = fn() { 1 / 0 }\nreturn f()", []string{
			"t:1:18: division by zero",
			"    1 | let f = fn() { 1 / 0 }",
			"      |                  ^",
			"t:2:9: note: 'f' was called here",
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := Source{Name: "t", Text: tt.src}.Error(run(tt.src))
			if want := strings.Join(tt.want, "\n") + "\n"; got != want {
				t.Errorf("got\n%swant\n%s", got, want)
			}
		})
	}
}

func repeat(n int, line string) []string {
	lines := make([]string, n)
	for i := range lines {
		lines[i] = line
	}
	return lines
}

// Hidden calls in the middle of a deep recursion include those that tail calls
// have replaced.
func TestReplacedCallsAreCounted(t *testing.T) {
	calls := make([]evaluator.Call, 12)
	for i := range calls {
		calls[i] = evaluator.Call{Name: "f", Pos: token.Pos{Line: 1, Column: 1}}
	}
	calls[4].Replaced, calls[5].Replaced = 100, 1000
	got := Source{}.Error(&evaluator.Error{Pos: calls[0].Pos, Err: errors.New("failed"), Calls: calls})
	if want := "\nnote: 1102 more calls\n"; !strings.Contains(got, want) || strings.Count(got, "more calls") != 1 {
		t.Errorf("got\n%s, want it to contain %q once", got, want)
	}
}

func TestOtherErrors(t *testing.T) {
	if got := (Source{Name: "t", Text: "1"}).Error(errors.New("disk full")); got != "disk full\n" {
		t.Errorf("got %q", got)
	}
}

func TestAt(t *testing.T) {
	long := strings.Repeat("a", 100) + "X" + strings.Repeat("b", 100)
	for _, tt := range []struct {
		name, text   string
		line, column int
		excerpt      string
	}{
		{"tab", "\tx y", 1, 4, "    1 | \tx y\n      | \t  ^\n"},
		{"wide characters", `"한글🎉é" x`, 1, 8, "    1 | \"한글🎉é\" x\n      |  \u3000\u3000\u3000   ^\n"},
		{"control characters", "\x1b[31m x\r\n", 1, 7, "    1 | ?[31m x\n      |       ^\n"},
		{"long line", long, 1, 101, "    1 | " + long[20:140] + "\n      | " + strings.Repeat(" ", 80) + "^\n"},
		{"start of a long line", long, 1, 1, "    1 | " + long[:120] + "\n      | ^\n"},
		{"empty line", "a\n\nb", 2, 1, ""},
		{"line that does not exist", "a", 5, 1, ""},
		{"column that does not exist", "a", 1, 9, "    1 | a\n      |  ^\n"},
		{"large line number", strings.Repeat("\n", 99_999) + "x", 100_000, 1, "100000 | x\n      | ^\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			pos := token.Pos{Line: tt.line, Column: tt.column}
			if got, want := (Source{Text: tt.text}).At(pos, "here"), pos.String()+": here\n"+tt.excerpt; got != want {
				t.Errorf("got\n%swant\n%s", got, want)
			}
		})
	}
}

func FuzzError(f *testing.F) {
	for _, src := range []string{"let f = fn(n) { f(n - 1) / 0 }; f(1)", "x = 1", "while (\"한글\" + 1) {", "1 +\n\t@"} {
		f.Add(src)
	}
	f.Fuzz(func(t *testing.T, src string) {
		err := run(src)
		if err == nil {
			return
		}
		got := Source{Name: "t", Text: src}.Error(err)
		if !strings.HasPrefix(got, "t:") || !strings.HasSuffix(got, "\n") || utf8.ValidString(src) && !utf8.ValidString(got) {
			t.Errorf("%q:\n%s", src, got)
		}
	})
}
