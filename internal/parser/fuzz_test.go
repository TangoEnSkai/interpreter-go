package parser

import (
	"strings"
	"testing"
)

// FuzzParse checks that the parser handles any input, and that printing a
// program and parsing it again does not change it.
func FuzzParse(f *testing.F) {
	for _, src := range []string{
		"let x = 5", "let 5;", "1 + 2 * -3 == !x && y || z",
		"fn(a, b) { if (a) { return b } else if (b) { a[0](1) } }(1, 2)",
		"{\"a\": [1, 2,], 2: {}}[\"a\"]", "a\n(b)\n[c]\n-d", "\"\\n\\\"", "// comment\n}{)(][",
	} {
		f.Add(src)
	}
	f.Fuzz(func(t *testing.T, src string) {
		program, err := Parse(src)
		if err != nil {
			return
		}
		printed := program.String()
		again, err := Parse(printed)
		if err != nil {
			if strings.Contains(err.Error(), "nested too deeply") {
				return // the added parentheses count as nesting
			}
			t.Fatalf("printed program does not parse: %v\nsource:  %q\nprinted: %q", err, src, printed)
		}
		if got := again.String(); got != printed {
			t.Fatalf("printed program changes when parsed again\nsource: %q\nfirst:  %q\nsecond: %q", src, printed, got)
		}
	})
}
