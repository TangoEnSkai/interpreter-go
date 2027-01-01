package parser

import (
	"fmt"
	"strings"

	"github.com/TangoEnSkai/interpreter-go/internal/token"
)

// Error is a single problem in the source text.
type Error struct {
	Pos  token.Pos
	Msg  string
	Hint string // what to do instead, for some typical mistakes, or ""
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %s", e.Pos, e.Msg) }

// SyntaxError reports that a program could not be parsed.
type SyntaxError struct {
	// Errors lists the problems found, in source order. It is not empty.
	Errors []*Error
	// Incomplete is set if the first problem is that the source ends too
	// early. Adding more text could then make it valid.
	Incomplete bool
}

func (e *SyntaxError) Error() string {
	msgs := make([]string, len(e.Errors))
	for i, err := range e.Errors {
		msgs[i] = err.Error()
	}
	return strings.Join(msgs, "\n")
}
