package parser

import (
	"testing"
	"time"

	"github.com/TangoEnSkai/interpreter-go/gopher/ast"
	"github.com/TangoEnSkai/interpreter-go/gopher/lexer"
)

// parse fails the test instead of hanging when the parser does not return.
func parse(t *testing.T, input string) (*ast.Program, []string) {
	t.Helper()
	type result struct {
		program *ast.Program
		errors  []string
	}
	done := make(chan result, 1)
	go func() {
		p := New(lexer.New(input))
		program := p.ParseProgram()
		done <- result{program, p.Errors()}
	}()

	select {
	case r := <-done:
		return r.program, r.errors
	case <-time.After(5 * time.Second):
		t.Fatalf("parser did not return for %q", input)
		return nil, nil
	}
}

func TestMissingSemicolon(t *testing.T) {
	for _, input := range []string{"let x = 5", "let x =", "return 5", "return"} {
		program, errors := parse(t, input)
		if len(program.Statements) != 1 {
			t.Errorf("%q: got %d statements, want 1", input, len(program.Statements))
		}
		if len(errors) != 0 {
			t.Errorf("%q: unexpected errors %v", input, errors)
		}
	}
}

func TestBrokenLetStatementIsDropped(t *testing.T) {
	program, errors := parse(t, "let = 5; let y 10; let z = 1;")
	if len(errors) != 2 {
		t.Errorf("got errors %v, want 2", errors)
	}
	if len(program.Statements) != 1 {
		t.Fatalf("got %d statements, want only the valid one", len(program.Statements))
	}
	if got := program.TokenLiteral(); got != "let" {
		t.Errorf("TokenLiteral() = %q, want %q", got, "let")
	}
}
