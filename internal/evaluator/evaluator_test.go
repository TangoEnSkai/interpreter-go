package evaluator

import (
	"errors"
	"runtime"
	"strings"
	"testing"

	"github.com/TangoEnSkai/interpreter-go/internal/object"
	"github.com/TangoEnSkai/interpreter-go/internal/parser"
)

// run executes a program and returns its value, or its error, as text, and what
// it printed.
func run(t *testing.T, src string) (value, output string) {
	t.Helper()
	program, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("Parse(%.200q): %v", src, err)
	}
	var out strings.Builder
	result, err := New(&out).Run(program, object.NewEnvironment(nil))
	if err != nil {
		var evalErr *Error
		if !errors.As(err, &evalErr) {
			t.Fatalf("Run(%q) returned a %T, want an *Error", src, err)
		}
		return "error " + err.Error(), out.String()
	}
	return object.Inspect(result), out.String()
}

func TestRun(t *testing.T) {
	tests := []struct{ name, src, want string }{
		{"empty program", "", "null"},
		{"let has no value", "let x = 1", "null"},
		{"last statement", "1; 2; 3", "3"},

		{"arithmetic", "(5 + 10 * 2 + 15 / 3) * 2 - 10", "50"},
		{"division truncates", "[7 / 2, -7 / 2, 7 % 3, -7 % 3]", "[3, -3, 1, -1]"},
		{"overflow wraps around", "9223372036854775807 + 1", "-9223372036854775808"},
		{"smallest integer divided by -1", "(-9223372036854775807 - 1) / -1", "-9223372036854775808"},
		{"division by zero", "1 / 0", "error 1:3: division by zero"},
		{"remainder by zero", "1 % 0", "error 1:3: division by zero"},
		{"comparison", "[1 < 2, 2 < 1, 1 <= 1, 1 > 2, 2 > 1, 1 >= 2]", "[true, false, true, false, true, false]"},
		{"not", "[!true, !false, !null, !0, !!5]", "[false, true, true, false, true]"},
		{"minus on a boolean", "-true", "error 1:1: operator - is not defined for boolean"},
		{"mixed operands", "1 + true", "error 1:3: operator + is not defined for integer and boolean"},
		{"operator undefined for type", "true + true", "error 1:6: operator + is not defined for boolean and boolean"},
		{"string minus string", `"a" - "b"`, "error 1:5: operator - is not defined for string and string"},

		{"equality", `[1 == 1, 1 != 1, "a" == "a", true == false, null == null]`, "[true, false, true, false, true]"},
		{"different types are not equal", `[1 == "1", 0 == false, null == false, [] == null]`, "[false, false, false, false]"},
		{"arrays cannot be compared", "[1] == [1]", "error 1:5: cannot compare array and array"},
		{"functions cannot be compared", "len != len", "error 1:5: cannot compare function and function"},

		{"and", "[true && 1, true && null, false && 1]", "[true, false, false]"},
		{"or", "[false || 1, false || null, true || 1]", "[true, false, true]"},
		{"and stops early", "false && 1 / 0", "false"},
		{"or stops early", "true || 1 / 0", "true"},
		{"error on the right of and", "true && 1 / 0", "error 1:11: division by zero"},

		{"if", "if (1 < 2) { 10 }", "10"},
		{"if without else", "if (false) { 10 }", "null"},
		{"else", "if (null) { 10 } else { 20 }", "20"},
		{"else if", "let f = fn(n) { if (n < 0) { -1 } else if (n == 0) { 0 } else { 1 } }; [f(-5), f(0), f(5)]", "[-1, 0, 1]"},
		{"zero and empty values are true", `if (0) { if ("") { if ([]) { 1 } } }`, "1"},
		{"block has its own scope", "let x = 1; if (true) { let x = 2 }; x", "1"},
		{"block sees the outer scope", "let x = 1; if (true) { x + 1 }", "2"},

		{"undefined name", "x", "error 1:1: undefined name x"},
		{"redefinition", "let x = 1; let x = x + 1; x", "2"},

		{"function", "let add = fn(a, b) { a + b }; add(1, add(2, 3))", "6"},
		{"immediate call", "fn(x) { x * 2 }(21)", "42"},
		{"function without value", "fn() { let x = 1 }()", "null"},
		{"early return", "fn(x) { if (x) { return 1 }; 2 }(true)", "1"},
		{"return without value", "fn() { return; 1 }()", "null"},
		{"return leaves only one function", "let f = fn() { return 1 }; fn() { f(); 2 }()", "2"},
		{"return inside an operand", "fn() { 1 + if (true) { return 5 } }()", "5"},
		{"return inside an argument", "fn() { len(if (true) { return 5 }) }()", "5"},
		{"return at the top level ends the program", "return 1; 2", "1"},
		{"closure", "let adder = fn(a) { fn(b) { a + b } }; adder(1)(2)", "3"},
		{"closures do not see the caller", "let f = fn() { y }; fn(y) { f() }(1)", "error 1:16: undefined name y"},
		{"recursion", "let fib = fn(n) { if (n < 2) { n } else { fib(n - 1) + fib(n - 2) } }; fib(15)", "610"},
		{"mutual recursion", "let even = fn(n) { n == 0 || odd(n - 1) }; let odd = fn(n) { n != 0 && even(n - 1) }; [even(10), even(7)]", "[true, false]"},
		{"too few arguments", "fn(a, b) { a }(1)", "error 1:15: wrong number of arguments: want 2, got 1"},
		{"not a function", "5(1)", "error 1:2: integer is not a function"},
		{"arguments are evaluated in order", "fn(a, b) { a }(x, y)", "error 1:16: undefined name x"},
		{"function value", "fn(a) { a + 1 }", "fn(a) { (a + 1); }"},

		{"string concatenation", `"foo" + "bar"`, `"foobar"`},
		{"string comparison", `["a" < "b", "b" <= "a", "a" > "b", "b" >= "b"]`, "[true, false, false, true]"},
		{"string index counts characters", `["héllo"[1], "héllo"[4], "a"[1], "a"[-1]]`, `["é", "o", null, null]`},

		{"array", "[1, 1 + 1, [3]]", "[1, 2, [3]]"},
		{"array index", "let a = [1, 2, 3]; [a[0], a[1 + 1], a[3], a[-1]]", "[1, 3, null, null]"},
		{"array index of wrong type", "[1][true]", "error 1:5: array index must be an integer, not boolean"},
		{"index of a number", "1[0]", "error 1:2: integer cannot be indexed"},

		{"hash", `{"b": 1, true: 2, 3: [4]}`, `{"b": 1, true: 2, 3: [4]}`},
		{"hash keys of different types", `let h = {1: "int", "1": "string", null: "null"}; [h[1], h["1"], h[null], h[2]]`, `["int", "string", "null", null]`},
		{"later hash key wins", "{1: 1, 2: 2, 1: 3}", "{1: 3, 2: 2}"},
		{"array as hash key", "{[1]: 2}", "error 1:2: array cannot be a hash key"},
		{"lookup of an array", "{}[[1]]", "error 1:4: array cannot be a hash key"},

		{"len", `[len(""), len("héllo"), len([1, 2]), len({1: 2})]`, "[0, 5, 2, 1]"},
		{"len of a number", "len(1)", "error 1:4: len: argument must be a string, an array or a hash, not integer"},
		{"len without argument", "len()", "error 1:4: len: wrong number of arguments: want 1, got 0"},
		{"first and last", "[first([1, 2, 3]), last([1, 2, 3]), first([]), last([])]", "[1, 3, null, null]"},
		{"first of a string", `first("abc")`, "error 1:6: first: argument must be an array, not string"},
		{"rest", "[rest([1, 2, 3]), rest([1]), rest([])]", "[[2, 3], [], null]"},
		{"push", "let a = [1]; let b = push(a, 2); [a, b]", "[[1], [1, 2]]"},
		{"push does not overwrite shared elements", "let a = [1, 2, 3]; let r = rest(a); let x = push(r, 4); let y = push(r, 5); [a, x, y]", "[[1, 2, 3], [2, 3, 4], [2, 3, 5]]"},
		{"push without value", "push([])", "error 1:5: push: wrong number of arguments: want 2, got 1"},
		{"keys", `keys({"b": 1, "a": 2})`, `["b", "a"]`},
		{"keys of an array", "keys([])", "error 1:5: keys: argument must be a hash, not array"},
		{"set", `let a = {"x": 1}; let b = set(a, "y", 2); let c = set(b, "x", 3); [a, b, c, len(a), len(c)]`, `[{"x": 1}, {"x": 1, "y": 2}, {"x": 3, "y": 2}, 1, 2]`},
		{"set twice on the same hash", "let a = {1: 1}; let b = set(a, 2, 2); let c = set(a, 3, 3); [b, c, a]", "[{1: 1, 2: 2}, {1: 1, 3: 3}, {1: 1}]"},
		{"set does not change earlier keys", "let a = {1: 1}; let b = set(a, 2, 2); let k = keys(b); let c = set(a, 3, 3); [k, keys(c)]", "[[1, 2], [1, 3]]"},
		{"set with an array as key", "set({}, [1], 2)", "error 1:4: set: array cannot be a hash key"},
		{"set on an array", "set([1], 0, 2)", "error 1:4: set: argument must be a hash, not array"},
		{"set without value", "set({}, 1)", "error 1:4: set: wrong number of arguments: want 3, got 2"},
		{"str", `[str(1), str("a"), str([1, "a"]), str(null)]`, `["1", "a", "[1, \"a\"]", "null"]`},
		{"built-in names can be redefined", "let len = 5; len", "5"},
		{"built-in value", "len", "builtin len"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, _ := run(t, tt.src); got != tt.want {
				t.Errorf("%s\n got %s\nwant %s", tt.src, got, tt.want)
			}
		})
	}
}

func TestPuts(t *testing.T) {
	value, out := run(t, `puts("a\tb", 1, ["x"]); puts()`)
	if want := "a\tb\n1\n[\"x\"]\n"; out != want || value != "null" {
		t.Errorf("printed %q with value %s, want %q and null", out, value, want)
	}
}

type brokenWriter struct{}

var errBroken = errors.New("broken")

func (brokenWriter) Write([]byte) (int, error) { return 0, errBroken }

func TestPutsReportsWriteErrors(t *testing.T) {
	program, err := parser.Parse("puts(1)")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(brokenWriter{}).Run(program, object.NewEnvironment(nil)); !errors.Is(err, errBroken) {
		t.Errorf("got error %v, want it to wrap %v", err, errBroken)
	}
}

// Runaway programs must fail with an error. Exhausting the Go stack would kill
// the test process.
func TestRunawayPrograms(t *testing.T) {
	const deep = 3000
	for name, tt := range map[string]struct{ src, want string }{
		"recursion":            {"let f = fn() { f(); 1 }; f()", "stack overflow"},
		"recursion in operand": {"let f = fn(n) { 1 + f(n + 1) }; f(0)", "stack overflow"},
		"recursion in if":      {"let f = fn(n) { if (true) { if (true) { f(n) }; 1 } }; f(0)", "stack overflow"},
		"recursion in array":   {"let f = fn(n) { [{1: f(n)}] }; f(0)", "stack overflow"},
		"recursion in index":   {"let f = fn(n) { [1][f(n)] }; f(0)", "stack overflow"},
		"recursion in prefix":  {"let f = fn(n) { !f(n) && true }; f(0)", "stack overflow"},
		"doubling string":      {`let f = fn(s) { f(s + s) }; f("a")`, "string is too long"},
		"doubling array":       {"let f = fn(a, n) { if (n == 0) { a } else { f([a, a], n - 1) } }; str(f(1, 90))", "string is too long"},
		"deep expression":      {strings.Repeat("(1 + ", deep) + "x" + strings.Repeat(")", deep), "undefined name x"},
	} {
		t.Run(name, func(t *testing.T) {
			if got, _ := run(t, tt.src); !strings.Contains(got, tt.want) {
				t.Errorf("got %.200s, want an error containing %q", got, tt.want)
			}
		})
	}
}

// Every call below still holds the list it was called with. If each of these
// lists had its own copy of the elements, they would take 800 MB.
func TestGrowingListsAreCheap(t *testing.T) {
	for name, src := range map[string]string{
		"list":    "let go = fn(i, list) { if (i == 10000) { len(list) } else { go(i + 1, push(list, i)) } }; go(0, [])",
		"hash":    "let go = fn(i, h) { if (i == 10000) { len(h) } else { go(i + 1, set(h, i, i)) } }; go(0, {})",
		"counter": "let go = fn(i, h) { if (h[i % 2000] == 4) { i } else { go(i + 1, set(h, i % 2000, i / 2000)) } }; go(0, {})",
		"queue":   "let go = fn(i, list) { if (i == 10000) { len(list) } else { go(i + 1, rest(push(push(list, i), i))) } }; go(0, [])",
	} {
		t.Run(name, func(t *testing.T) {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			if got, _ := run(t, src); got != "10000" {
				t.Errorf("got %s, want 10000", got)
			}
			runtime.ReadMemStats(&after)
			if mb := (after.TotalAlloc - before.TotalAlloc) >> 20; mb > 100 {
				t.Errorf("allocated %d MB, want less than 100", mb)
			}
		})
	}
}

// Calls in tail position replace the function that makes them.
func TestTailCalls(t *testing.T) {
	for name, tt := range map[string]struct{ src, want string }{
		"last statement":    {"let f = fn(i) { let j = i + 1; if (j > 300000) { j } else { f(j) } }; f(0)", "300001"},
		"return":            {"let f = fn(i) { if (i == 300000) { return i }; return f(i + 1) }; f(0)", "300000"},
		"return in an if":   {"let f = fn(i) { if (i < 300000) { if (true) { return f(i + 1) } }; i }; f(0)", "300000"},
		"return in operand": {"let f = fn(i) { 1 + if (i < 300000) { return f(i + 1) } else { i } }; f(0)", "300001"},
		"else if":           {"let f = fn(i) { if (i == 300000) { i } else if (i % 2 == 0) { f(i + 1) } else { f(i + 1) } }; f(0)", "300000"},
		"two functions":     {"let even = fn(n) { if (n == 0) { true } else { odd(n - 1) } }; let odd = fn(n) { if (n == 0) { false } else { even(n - 1) } }; even(300001)", "false"},
		"function value":    {"let f = fn(i, next) { if (i == 300000) { i } else { next(i + 1, next) } }; f(0, f)", "300000"},
		"closure":           {"let count = fn(to) { let go = fn(i) { if (i == to) { i } else { go(i + 1) } }; go(0) }; [count(300000), count(1)]", "[300000, 1]"},

		"at the top level":             {"let f = fn(x) { x * 2 }; return f(21)", "42"},
		"in an if at the top level":    {"let f = fn(x) { x * 2 }; if (true) { f(21) }", "42"},
		"as an argument":               {"let f = fn(x) { x * 2 }; fn() { f(f(f(1))) }()", "8"},
		"only the last statement":      {"let f = fn(x) { 1 / x }; fn() { f(0); 5 }()", "error 1:19: division by zero"},
		"before the last statement":    {"let f = fn(x) { x * 2 }; fn() { f(1); if (true) { f(2) }; 5 }()", "5"},
		"built-in function":            {"fn() { len([1, 2]) }()", "2"},
		"wrong number of arguments":    {"let f = fn(x) { x }; fn() { f() }()", "error 1:30: wrong number of arguments: want 1, got 0"},
		"result of and is a boolean":   {"let f = fn() { 5 }; fn() { true && f() }()", "true"},
		"arguments of the next call":   {"let f = fn(a, b) { if (a == 0) { b } else { f(a - 1, a) } }; f(3, 0)", "1"},
		"variables of every round":     {"let f = fn(i, fs) { if (i == 3) { fs } else { f(i + 1, push(fs, fn() { i })) } }; let fs = f(0, []); [fs[0](), fs[1](), fs[2]()]", "[0, 1, 2]"},
		"error in the function called": {"let f = fn(x) { x / 0 }; fn() { f(1) }()", "error 1:19: division by zero"},
	} {
		t.Run(name, func(t *testing.T) {
			if got, _ := run(t, tt.src); got != tt.want {
				t.Errorf("%s\n got %s\nwant %s", tt.src, got, tt.want)
			}
		})
	}
}

func TestEvaluatorIsUsableAfterAnError(t *testing.T) {
	e, env := New(&strings.Builder{}), object.NewEnvironment(nil)
	for range 3 {
		for _, src := range []string{"let f = fn() { f(); 1 }; f()", "1 + 1"} {
			program, err := parser.Parse(src)
			if err != nil {
				t.Fatal(err)
			}
			value, err := e.Run(program, env)
			if src == "1 + 1" && (err != nil || value != object.Integer(2)) {
				t.Fatalf("got %v, %v after an error; want 2", value, err)
			}
		}
	}
}

// interruptingWriter stops the program as soon as it prints something.
type interruptingWriter struct{ e *Evaluator }

func (w *interruptingWriter) Write(p []byte) (int, error) {
	w.e.Interrupt()
	return len(p), nil
}

func TestInterrupt(t *testing.T) {
	w := &interruptingWriter{}
	w.e = New(w)
	env := object.NewEnvironment(nil)
	for _, tt := range []struct{ src, want string }{
		{"let fib = fn(n) { if (n < 2) { n } else { fib(n - 1) + fib(n - 2) } }; puts(1); fib(100)", "interrupted"},
		{"fib(10)", ""}, // the next program runs normally
	} {
		program, err := parser.Parse(tt.src)
		if err != nil {
			t.Fatal(err)
		}
		_, err = w.e.Run(program, env)
		if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.HasSuffix(err.Error(), tt.want)) {
			t.Errorf("%s: got error %v, want %q", tt.src, err, tt.want)
		}
	}
}

func TestMaxSteps(t *testing.T) {
	for _, src := range []string{
		"let fib = fn(n) { if (n < 2) { n } else { fib(n - 1) + fib(n - 2) } }; fib(100)",
		"let f = fn() { f() }; f()", // tail calls never run out of stack
		"let f = fn() { return f() }; f()",
	} {
		program, err := parser.Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		e := New(&strings.Builder{})
		e.MaxSteps = 10_000
		if _, err := e.Run(program, object.NewEnvironment(nil)); err == nil || !strings.Contains(err.Error(), "step limit") {
			t.Errorf("%s: got error %v, want the step limit to be reported", src, err)
		}
	}
}
