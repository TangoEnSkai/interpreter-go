package check

import (
	"strings"
	"testing"

	"github.com/TangoEnSkai/interpreter-go/internal/parser"
)

func TestUndefined(t *testing.T) {
	tests := []struct{ name, src, want string }{
		{"empty program", "", ""},
		{"defined before", "let x = 1; x", ""},
		{"defined nowhere", "x", "1:1 x"},
		{"every use, in order", "x; y(x)", "1:1 x, 1:4 y, 1:6 x"},
		{"built-in", "len", ""},
		{"built-in defined again", "let len = 1; len", ""},

		{"function that does not run", "fn() { x }", "1:8 x"},
		{"branch that does not run", "if (false) { x } else { y }", "1:14 x, 1:25 y"},
		{"else if", "if (false) { 1 } else if (x) { 2 }", "1:27 x"},
		{"parameter", "fn(a, b) { a + b + c }", "1:20 c"},
		{"parameter outside", "fn(a) { a }; a", "1:14 a"},
		{"surrounding function", "fn(a) { fn(b) { a + b } }", ""},
		{"own name", "let f = fn(n) { f(n) }", ""},
		{"defined later", "let f = fn() { g() }; let g = fn() { 1 }; f()", ""},
		{"defined later in a function", "fn() { let f = fn() { x }; let x = 1; f() }", ""},
		{"defined in a block that has ended", "if (true) { let x = 1 }; x", "1:26 x"},
		{"defined in another function", "fn() { let x = 1 }; fn() { x }", "1:28 x"},
		{"block inside a function", "fn(a) { if (a) { let x = a; x } else { x } }", "1:40 x"},
		{"let uses the outer name", "let x = 1; if (true) { let x = x + 1; x }", ""},

		{"everywhere in expressions", "let v = [a, {b: c}]; -d; e + f; g[h]; return i", "1:10 a, 1:14 b, 1:17 c, 1:23 d, 1:26 e, 1:30 f, 1:33 g, 1:35 h, 1:46 i"},
		{"return without value", "fn() { return }", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			program, err := parser.Parse(tt.src)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, id := range Undefined(program, func(name string) bool { return name == "len" }) {
				got = append(got, id.Pos().String()+" "+id.Name)
			}
			if s := strings.Join(got, ", "); s != tt.want {
				t.Errorf("%s\n got %q\nwant %q", tt.src, s, tt.want)
			}
		})
	}
}
