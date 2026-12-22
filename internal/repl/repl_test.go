package repl

import (
	"errors"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name, in string
		want     []string // output without the prompts, line by line
	}{
		{"no input", "", nil},
		{"value", "1 + 2\n", []string{"3"}},
		{"string values are quoted", `"a" + "b"` + "\n", []string{`"ab"`}},
		{"null is not printed", "let x = 1\nputs(x)\n", []string{"1"}},
		{"definitions persist", "let x = 2\nlet double = fn(n) { n * x }\ndouble(21)\n", []string{"42"}},
		{"several lines", "let f = fn(n) {\nn + 1\n}\nf(1)\n", []string{"2"}},
		{"syntax error", "let 1\n2\n", []string{"1:5: expected identifier, found 1", "2"}},
		{"runtime error", "let x = 1\nx + y\nx\n", []string{"1:5: undefined name y", "1"}},
		{"runaway recursion", "let f = fn() { f() }\nf()\n1\n", []string{"1:16: stack overflow: too many nested function calls", "1"}},
		{"empty line abandons a program", "f(1,\n\n2\n", []string{"3:1: expected an expression, found end of input", "2"}},
		{"last line without newline", "1\n2", []string{"1", "2"}},
		{"long line", `"` + strings.Repeat("a", 100_000) + `" == ""` + "\n", []string{"false"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			if err := Run(strings.NewReader(tt.in), &out); err != nil {
				t.Fatal(err)
			}
			text := strings.NewReplacer(prompt, "", promptMore, "").Replace(out.String())
			got := strings.TrimSuffix(text, "\n")
			if want := strings.Join(append(tt.want, ""), "\n"); got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

func TestPrompts(t *testing.T) {
	var out strings.Builder
	if err := Run(strings.NewReader("(1\n+ 2)\n"), &out); err != nil {
		t.Fatal(err)
	}
	if want := prompt + promptMore + "3\n" + prompt + "\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

type brokenWriter struct{}

var errBroken = errors.New("broken")

func (brokenWriter) Write([]byte) (int, error) { return 0, errBroken }

func TestRunReportsWriteErrors(t *testing.T) {
	if err := Run(strings.NewReader("1\n"), brokenWriter{}); !errors.Is(err, errBroken) {
		t.Errorf("got %v, want %v", err, errBroken)
	}
}
