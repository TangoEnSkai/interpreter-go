package repl

import (
	"errors"
	"os"
	"slices"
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
		{"syntax error", "let 1\n2\n", []string{"1:5: expected identifier, found 1", "    1 | let 1", "      |     ^", "2"}},
		{"runtime error", "let x = 1\nx + y\nx\n", []string{"2:5: undefined name y", "    2 | x + y", "      |     ^", "1"}},
		{"runtime error in an earlier function", "let f = fn(x) {\n1 / x\n}\nf(1)\nf(0)\n", []string{"1", "2:3: division by zero", "    2 | 1 / x", "      |   ^", "5:2: note: 'f' was called here"}},
		{"line numbers after errors", "let 1\n(2\n\n3 / 0\n", []string{"1:5: expected identifier, found 1", "    1 | let 1", "      |     ^", "4:1: expected ), found end of input", "4:3: division by zero", "    4 | 3 / 0", "      |   ^"}},
		{"runaway recursion", "let f = fn() { f() + 1 }\nf()\n1\n", []string{"1:17: stack overflow: too many nested function calls", "    1 | let f = fn() { f() + 1 }", "      |                 ^",
			"1:17: note: 'f' was called here", "1:17: note: 'f' was called here", "1:17: note: 'f' was called here", "1:17: note: 'f' was called here", "1:17: note: 'f' was called here", "note: 49990 more calls", "1:17: note: 'f' was called here", "1:17: note: 'f' was called here", "1:17: note: 'f' was called here", "1:17: note: 'f' was called here", "2:2: note: 'f' was called here", "1"}},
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

// pressingWriter presses Ctrl-C when the program prints something for the first time.
type pressingWriter struct {
	strings.Builder
	t       *testing.T
	pressed bool
}

func (w *pressingWriter) Write(p []byte) (int, error) {
	if !w.pressed && string(p) == "started\n" {
		w.pressed = true
		process, err := os.FindProcess(os.Getpid())
		if err == nil {
			err = process.Signal(os.Interrupt)
		}
		if err != nil {
			w.t.Skip("cannot send the signal: ", err) // on Windows
		}
	}
	return w.Builder.Write(p)
}

const endless = "let f = fn(n) { if (n < 2) { n } else { f(n - 1) + f(n - 2) } }"

func TestCtrlC(t *testing.T) {
	out := &pressingWriter{t: t}
	in := "let x = 5\n" + endless + "\nif (true) { puts(\"started\"); f(100) }\nx\n"
	if err := Run(strings.NewReader(in), out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.ReplaceAll(out.String(), prompt, ""), "\n")
	if len(lines) < 4 || lines[0] != "started" || !strings.HasSuffix(lines[1], ": interrupted") || !slices.Contains(lines, "5") {
		t.Errorf("got %q, want the program to be interrupted and x to keep its value", lines)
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
