package parser

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/TangoEnSkai/interpreter-go/internal/ast"
	"github.com/TangoEnSkai/interpreter-go/internal/token"
)

// parse calls Parse and fails the test if it does not return, which is how the
// first version of this parser reacted to a missing semicolon.
func parse(t *testing.T, src string) (*ast.Program, error) {
	t.Helper()
	type result struct {
		program *ast.Program
		err     error
	}
	done := make(chan result, 1)
	go func() {
		program, err := Parse(src)
		done <- result{program, err}
	}()
	select {
	case r := <-done:
		return r.program, r.err
	case <-time.After(10 * time.Second):
		t.Fatalf("Parse does not terminate")
		return nil, nil
	}
}

func TestParse(t *testing.T) {
	// want is the program printed with explicit parentheses, one statement per
	// line.
	tests := []struct{ name, src, want string }{
		{"empty", "", ""},
		{"only semicolons", ";;", ""},

		{"let", "let x = 5;", "let x = 5;"},
		{"let without semicolon", "let x = 5", "let x = 5;"},
		{"return", "return 5;", "return 5;"},
		{"return without value", "return;", "return;"},
		{"return before brace", "fn() { return }", "fn() { return; };"},
		{"newline ends a statement", "let x = 1\nlet y = 2\nx", "let x = 1;\nlet y = 2;\nx;"},
		{"semicolons on one line", "1; 2; 3", "1;\n2;\n3;"},

		{"literals", `[1, true, false, null, "a\"b"]`, `[1, true, false, null, "a\"b"];`},
		{"prefix", "!-a", "(!(-a));"},
		{"sum is left associative", "a + b - c", "((a + b) - c);"},
		{"product is left associative", "a * b / c % d", "(((a * b) / c) % d);"},
		{"product before sum", "a + b * c - d", "((a + (b * c)) - d);"},
		{"sum before comparison", "a + 1 < b * 2", "((a + 1) < (b * 2));"},
		{"comparison before equality", "a <= b == c >= d", "((a <= b) == (c >= d));"},
		{"equality before and", "a == b && c != d", "((a == b) && (c != d));"},
		{"and before or", "a || b && c || d", "((a || (b && c)) || d);"},
		{"prefix before product", "-a * !b", "((-a) * (!b));"},
		{"postfix before prefix", "-a[0](1)", "(-a[0](1));"},
		{"parentheses", "(a + b) * c", "((a + b) * c);"},

		{"call", "f(1, a + b, g())", "f(1, (a + b), g());"},
		{"call of a literal", "fn(x) { x }(5)", "fn(x) { x; }(5);"},
		{"index", "a[1 + 1][b]", "a[(1 + 1)][b];"},
		{"function", "fn(a, b) { a; b }", "fn(a, b) { a; b; };"},
		{"empty function", "fn() {}", "fn() { };"},
		{"if", "if (a < b) { a }", "if ((a < b)) { a; };"},
		{"if else", "if (a) { b } else { c }", "if (a) { b; } else { c; };"},
		{"else if", "if (a) { b } else if (c) { d } else { e }", "if (a) { b; } else { if (c) { d; } else { e; }; };"},
		{"if as operand", "1 + if (a) { b }", "(1 + if (a) { b; });"},
		{"hash", `{"a": 1, b: 2 + 3, 4: {}}`, `{"a": 1, b: (2 + 3), 4: {}};`},
		{"trailing commas", "[1, 2,]; f(a,); {1: 2,}", "[1, 2];\nf(a);\n{1: 2};"},

		{"operator on a new line starts a statement", "a\n-b", "a;\n(-b);"},
		{"parenthesis on a new line starts a statement", "a\n(b)", "a;\nb;"},
		{"bracket on a new line starts a statement", "a\n[b]", "a;\n[b];"},
		{"operator at the end of a line continues", "a +\nb", "(a + b);"},
		{"newlines inside brackets", "(a\n+ b\n)\n[\n1\n,\n2\n]", "(a + b);\n[1, 2];"},
		{"newlines in a block inside brackets", "f(fn() {\na\n-b\n})", "f(fn() { a; (-b); });"},
		{"else on a new line", "if (a) { b }\nelse { c }", "if (a) { b; } else { c; };"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			program, err := parse(t, tt.src)
			if err != nil {
				t.Fatalf("Parse(%q): %v", tt.src, err)
			}
			got := program.String()
			if got != tt.want {
				t.Errorf("Parse(%q)\n got %s\nwant %s", tt.src, got, tt.want)
			}
			again, err := parse(t, got)
			if err != nil {
				t.Fatalf("parsing the printed program %q: %v", got, err)
			}
			if again.String() != got {
				t.Errorf("printed program changes when parsed again\n got %s\nwant %s", again, got)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name, src  string
		want       []string
		incomplete bool
	}{
		{name: "missing name", src: "let 5;", want: []string{"1:5: expected identifier, found 5"}},
		{name: "missing assign", src: "let x 5;", want: []string{"1:7: expected =, found 5"}},
		{name: "keyword as name", src: "let if = 5;", want: []string{"1:5: expected identifier, found if"}},
		{name: "missing operand", src: "1 + ;", want: []string{"1:5: expected an expression, found ;"}},
		{name: "two expressions on a line", src: "1 2", want: []string{"1:3: expected ; or a new line, found 2"}},
		{name: "stray brace", src: "}", want: []string{"1:1: expected an expression, found }"}},
		{name: "missing comma", src: "[1 2]", want: []string{"1:4: expected , or ], found 2"}},
		{name: "missing hash value", src: "{1}", want: []string{"1:3: expected :, found }"}},
		{name: "integer too large", src: "9223372036854775808", want: []string{"1:1: integer 9223372036854775808 is too large"}},
		{name: "duplicate parameter", src: "fn(a, a) {}", want: []string{"1:7: duplicate parameter a"}},
		{name: "parameter is not a name", src: "fn(1) {}", want: []string{"1:4: expected identifier, found 1"}},
		{name: "illegal token", src: "1 + @", want: []string{"1:5: unexpected character '@'"}},
		{name: "unterminated string", src: `"abc`, want: []string{"1:1: string is not terminated"}},

		{name: "one error per statement", src: "let 1 = 2\nlet x = \nlet ok = 3\nlet = 4",
			want: []string{"1:5: expected identifier, found 1", "3:1: expected an expression, found let", "4:5: expected identifier, found ="}},
		{name: "recovery inside a block", src: "fn() {\nlet 1\nlet 2\n}\nlet 3",
			want: []string{"2:5: expected identifier, found 1", "3:5: expected identifier, found 2", "5:5: expected identifier, found 3"}},
		{name: "recovery skips nested braces", src: "let 1 = fn() { a; b }; let 2",
			want: []string{"1:5: expected identifier, found 1", "1:28: expected identifier, found 2"}},

		{name: "incomplete let", src: "let x =", want: []string{"1:8: expected an expression, found end of input"}, incomplete: true},
		{name: "incomplete block", src: "fn() {\n1", want: []string{"2:2: expected }, found end of input"}, incomplete: true},
		{name: "incomplete call", src: "f(1,", want: []string{"1:5: expected an expression, found end of input"}, incomplete: true},
		{name: "an earlier error is not incomplete", src: "fn() {\nlet 1", want: []string{"2:5: expected identifier, found 1", "2:6: expected }, found end of input"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			program, err := parse(t, tt.src)
			var syntaxErr *SyntaxError
			if !errors.As(err, &syntaxErr) {
				t.Fatalf("Parse(%q) = %v, %v; want a SyntaxError", tt.src, program, err)
			}
			if want := strings.Join(tt.want, "\n"); err.Error() != want {
				t.Errorf("Parse(%q)\n got %s\nwant %s", tt.src, err, want)
			}
			if syntaxErr.Incomplete != tt.incomplete {
				t.Errorf("Incomplete = %v, want %v", syntaxErr.Incomplete, tt.incomplete)
			}
		})
	}
}

func TestErrorCountIsLimited(t *testing.T) {
	_, err := parse(t, strings.Repeat("let 1\n", 1000))
	var syntaxErr *SyntaxError
	if !errors.As(err, &syntaxErr) || len(syntaxErr.Errors) != maxErrors {
		t.Errorf("got %v, want %d errors", err, maxErrors)
	}
}

func TestNestingLimit(t *testing.T) {
	const n = 1_000_000
	for name, src := range map[string]string{
		"parentheses": strings.Repeat("(", n),
		"brackets":    strings.Repeat("[", n),
		"hashes":      strings.Repeat("{1:", n),
		"prefix":      strings.Repeat("-", n) + "1",
		"infix chain": strings.Repeat("1+", n) + "1",
		"call chain":  "f" + strings.Repeat("()", n),
		"functions":   strings.Repeat("fn() {", n),
		"else if":     "if (1) {}" + strings.Repeat(" else if (1) {}", n),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := parse(t, src)
			if err == nil || !strings.Contains(err.Error(), "nested too deeply") {
				t.Errorf("got error %.200v, want a nesting error", err)
			}
		})
	}
	if _, err := parse(t, strings.Repeat("(", 1000)+"1"+strings.Repeat(")", 1000)); err != nil {
		t.Errorf("reasonable nesting is rejected: %v", err)
	}
}

func TestPositions(t *testing.T) {
	program, err := parse(t, "let x =\n  a + b(1)[2]")
	if err != nil {
		t.Fatal(err)
	}
	let := program.Statements[0].(*ast.LetStatement)
	sum := let.Value.(*ast.InfixExpression)
	index := sum.Right.(*ast.IndexExpression)
	for _, tt := range []struct {
		node ast.Node
		want token.Pos
	}{
		{program, token.Pos{Line: 1, Column: 1}},
		{let, token.Pos{Line: 1, Column: 1}},
		{let.Name, token.Pos{Line: 1, Column: 5}},
		{sum, token.Pos{Line: 2, Column: 5}},
		{sum.Left, token.Pos{Line: 2, Column: 3}},
		{index, token.Pos{Line: 2, Column: 11}},
		{index.Left, token.Pos{Line: 2, Column: 8}},
	} {
		if got := tt.node.Pos(); got != tt.want {
			t.Errorf("position of %s = %s, want %s", tt.node, got, tt.want)
		}
	}
}

func TestHints(t *testing.T) {
	const (
		loops  = "there are no loops. A function repeats something by calling itself."
		define = "to define a name, write let x = ..."
		change = "values never change. set(hash, key, x) returns a new hash."
		equals = "to compare two values, use ==."
	)
	for _, tt := range []struct {
		src  string
		want []string // hints of all errors
	}{
		{"for (let i = 0; i < 3; i = i + 1) {\nputs(i)\n}", []string{loops}},
		{"for i in list {\nputs(i)\n}\nx = 1", []string{loops, define}},
		{"while (x < 3) {\nx = x + 1\n}", []string{loops}},
		{"while (x = 3) { 1 }", []string{loops}},
		{"fn() { for (let i = 0; i < 3; i = i + 1) { 1 } }; x = 1", []string{loops, define}},
		{"fn() {\nfor (let i = 0; i < 3; i = i + 1) { 1 }\nx = 1\n}", []string{loops, define}},
		{"let while = 1; x = 1", []string{define}},
		{"while(fn() { x = 1 })", []string{define}},
		{"while(1) + fn() { 1 } 2", []string{loops}},
		{"x = 1", []string{define}},
		{"h[1] = 1", []string{change}},
		{"f(1) = 1", []string{""}},
		{"if (x = 1) { 2 }", []string{equals}},
		{"(x 1)", []string{""}},
		{"x 1", []string{""}},
		{"let x = y = 1", []string{""}},
		{"f(x = 1)", []string{""}},
	} {
		_, err := Parse(tt.src)
		var syntaxErr *SyntaxError
		if !errors.As(err, &syntaxErr) {
			t.Errorf("%s: got error %v, want a syntax error", tt.src, err)
			continue
		}
		var got []string
		for _, e := range syntaxErr.Errors {
			got = append(got, e.Hint)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s\n got hints %q (%v)\nwant %q", tt.src, got, err, tt.want)
		}
	}
}

func TestParseFrom(t *testing.T) {
	_, err := ParseFrom("1\nlet 2", 10)
	if err == nil || err.Error() != "11:5: expected identifier, found 2" {
		t.Errorf("got error %v, want it on line 11", err)
	}
}
