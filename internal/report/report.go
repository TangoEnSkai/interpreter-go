// Package report shows the errors of a program in the context of its source
// text:
//
//	average.gopher:1:42: division by zero
//	    1 | let average = fn(list) { sum(list, 0) / len(list) }
//	      |                                       ^
//	average.gopher:3:13: note: 'average' was called here
package report

import (
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/TangoEnSkai/interpreter-go/internal/evaluator"
	"github.com/TangoEnSkai/interpreter-go/internal/parser"
	"github.com/TangoEnSkai/interpreter-go/internal/token"
)

const (
	// maxCalls limits how many calls are shown from each end of a deep recursion.
	maxCalls = 5

	// Of a long line, maxWidth characters are shown, and maxBefore of them come
	// before the position.
	maxWidth  = 120
	maxBefore = 80
)

// Source is the text that positions refer to.
type Source struct {
	Name string // shown before the positions, unless it is empty
	Text string
}

// Error returns the lines to print for an error. Errors that are not about the
// program are shown without context.
func (s Source) Error(err error) string {
	var b strings.Builder
	var syntaxErr *parser.SyntaxError
	var evalErr *evaluator.Error
	switch {
	case errors.As(err, &syntaxErr):
		for _, e := range syntaxErr.Errors {
			b.WriteString(s.At(e.Pos, e.Msg))
			if e.Hint != "" {
				fmt.Fprintf(&b, "%shint: %s\n", s.prefix(": "), e.Hint)
			}
		}
	case errors.As(err, &evalErr):
		b.WriteString(s.At(evalErr.Pos, evalErr.Err.Error()))
		s.writeCalls(&b, evalErr.Calls)
	default:
		fmt.Fprintln(&b, err)
	}
	return b.String()
}

// At returns the lines to print for a message about a position.
func (s Source) At(pos token.Pos, message string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s%s: %s\n", s.prefix(":"), pos, message)
	s.writeLine(&b, pos)
	return b.String()
}

// prefix returns the name with a separator, if there is a name.
func (s Source) prefix(separator string) string {
	if s.Name == "" {
		return ""
	}
	return s.Name + separator
}

// writeLine writes the line of a position, and a marker below the column.
func (s Source) writeLine(b *strings.Builder, pos token.Pos) {
	rest := s.Text
	for range pos.Line - 1 {
		_, rest, _ = strings.Cut(rest, "\n")
	}
	text, _, _ := strings.Cut(rest, "\n")
	line := []rune(strings.TrimSuffix(text, "\r"))
	if len(line) == 0 {
		return
	}
	mark := min(pos.Column-1, len(line)) // the end of the input comes after the line
	start := max(mark-maxBefore, 0)
	end := min(start+maxWidth, len(line))

	fmt.Fprintf(b, "%5d | ", pos.Line)
	for _, r := range line[start:end] {
		if unicode.IsControl(r) && r != '\t' {
			r = '?' // it could have a meaning for the terminal
		}
		b.WriteRune(r)
	}
	b.WriteString("\n      | ")
	for _, r := range line[start:mark] {
		b.WriteRune(blank(r))
	}
	b.WriteString("^\n")
}

// blank returns white space that is as wide as r in a terminal.
func blank(r rune) rune {
	switch {
	case r == '\t':
		return '\t'
	case unicode.In(r, unicode.Hangul, unicode.Han, unicode.Hiragana, unicode.Katakana), 0x1F300 <= r && r <= 0x1FAFF:
		return '\u3000' // the white space of East Asian scripts, two columns wide
	}
	return ' '
}

// writeCalls writes where the active calls were made, the latest first. Of a
// deep recursion, only both ends are shown.
func (s Source) writeCalls(b *strings.Builder, calls []evaluator.Call) {
	shorten := len(calls) > 2*maxCalls+1
	hidden := 0
	for i, call := range calls {
		if shorten && i >= maxCalls && i < len(calls)-maxCalls {
			hidden += 1 + call.Replaced
			continue
		}
		switch {
		case hidden == 1:
			fmt.Fprintf(b, "%snote: 1 more call\n", s.prefix(": "))
		case hidden > 1:
			fmt.Fprintf(b, "%snote: %d more calls\n", s.prefix(": "), hidden)
		}
		hidden = call.Replaced

		name := "a function"
		if call.Name != "" {
			name = "'" + call.Name + "'"
		}
		fmt.Fprintf(b, "%s%s: note: %s was called here\n", s.prefix(":"), call.Pos, name)
	}
}
