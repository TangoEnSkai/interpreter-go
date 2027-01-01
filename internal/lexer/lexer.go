// Package lexer turns Gopher source text into tokens.
package lexer

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/TangoEnSkai/interpreter-go/internal/token"
)

// eof is returned by peek at the end of the input. It is not a valid rune, so
// it cannot be confused with a character of the program, not even with NUL.
const eof rune = -1

// Lexer reads tokens from a source text.
type Lexer struct {
	input  string
	offset int       // byte offset of the next character
	pos    token.Pos // position of the next character
}

// New returns a Lexer for input, whose first line has the given number.
func New(input string, line int) *Lexer {
	return &Lexer{input: input, pos: token.Pos{Line: line, Column: 1}}
}

// operators lists the operators and delimiters. The two-character ones are
// tried first, so that "==" is not read as "=" twice.
var operators = map[string]token.Type{
	"==": token.EQ, "!=": token.NOTEQ, "<=": token.LE, ">=": token.GE,
	"&&": token.AND, "||": token.OR,

	"=": token.ASSIGN, "+": token.PLUS, "-": token.MINUS, "!": token.BANG,
	"*": token.ASTERISK, "/": token.SLASH, "%": token.PERCENT,
	"<": token.LT, ">": token.GT,
	",": token.COMMA, ":": token.COLON, ";": token.SEMICOLON,
	"(": token.LPAREN, ")": token.RPAREN,
	"{": token.LBRACE, "}": token.RBRACE,
	"[": token.LBRACKET, "]": token.RBRACKET,
}

// NextToken returns the next token. At the end of the input it returns EOF, and
// keeps doing so.
//
// Malformed input yields an ILLEGAL token whose literal is an error message.
// Lexing can continue after it.
func (l *Lexer) NextToken() token.Token {
	l.skipSpaceAndComments()

	pos, start := l.pos, l.offset
	ch := l.peek()
	switch {
	case ch == eof:
		return token.Token{Type: token.EOF, Pos: pos}
	case isLetter(ch):
		l.skipWhile(isLetterOrDigit)
		word := l.input[start:l.offset]
		return token.Token{Type: token.LookupIdent(word), Literal: word, Pos: pos}
	case isDigit(ch):
		// Take letters too: "12ab" is one malformed number, not a number
		// followed by a name.
		l.skipWhile(isLetterOrDigit)
		number := l.input[start:l.offset]
		if strings.ContainsFunc(number, func(r rune) bool { return !isDigit(r) }) {
			return illegal(pos, "invalid number %s", number)
		}
		return token.Token{Type: token.INT, Literal: number, Pos: pos}
	case ch == '"':
		return l.readString()
	}

	for _, size := range []int{2, 1} {
		if start+size > len(l.input) {
			continue
		}
		op := l.input[start : start+size]
		if t, ok := operators[op]; ok {
			for range size { // every operator is ASCII
				l.advance()
			}
			return token.Token{Type: t, Literal: op, Pos: pos}
		}
	}

	l.advance()
	if l.offset-start == 1 && ch == utf8.RuneError {
		return illegal(pos, "invalid UTF-8 encoding")
	}
	return illegal(pos, "unexpected character %q", ch)
}

// readString reads a string literal, starting at the opening quote.
func (l *Lexer) readString() token.Token {
	pos := l.pos
	l.advance() // opening quote

	var value strings.Builder
	var bad *token.Token // the first error; reading continues to the closing quote
	fail := func(t token.Token) {
		if bad == nil {
			bad = &t
		}
	}
	for {
		at, start, ch := l.pos, l.offset, l.peek()
		if ch == eof || ch == '\n' {
			return illegal(pos, "string is not terminated")
		}
		l.advance()
		switch {
		case ch == '"':
			if bad != nil {
				return *bad
			}
			return token.Token{Type: token.STRING, Literal: value.String(), Pos: pos}
		case ch == utf8.RuneError && l.offset-start == 1:
			fail(illegal(at, "invalid UTF-8 encoding"))
		case ch == '\\':
			esc := l.peek()
			if esc == eof || esc == '\n' {
				continue // reported as unterminated
			}
			l.advance()
			if r, ok := escapes[esc]; ok {
				value.WriteRune(r)
			} else {
				fail(illegal(at, "unknown escape sequence \\%c", esc))
			}
		default:
			value.WriteRune(ch)
		}
	}
}

var escapes = map[rune]rune{'n': '\n', 't': '\t', 'r': '\r', '"': '"', '\\': '\\'}

func illegal(pos token.Pos, format string, args ...any) token.Token {
	return token.Token{Type: token.ILLEGAL, Literal: fmt.Sprintf(format, args...), Pos: pos}
}

// skipSpaceAndComments skips white space and comments, which run from // to the
// end of the line.
func (l *Lexer) skipSpaceAndComments() {
	for {
		l.skipWhile(func(r rune) bool { return r == ' ' || r == '\t' || r == '\n' || r == '\r' })
		if !strings.HasPrefix(l.input[l.offset:], "//") {
			return
		}
		l.skipWhile(func(r rune) bool { return r != '\n' })
	}
}

func (l *Lexer) skipWhile(match func(rune) bool) {
	for ch := l.peek(); ch != eof && match(ch); ch = l.peek() {
		l.advance()
	}
}

// peek returns the next character without consuming it, or eof.
func (l *Lexer) peek() rune {
	if l.offset >= len(l.input) {
		return eof
	}
	r, _ := utf8.DecodeRuneInString(l.input[l.offset:])
	return r
}

// advance consumes one character.
func (l *Lexer) advance() {
	r, size := utf8.DecodeRuneInString(l.input[l.offset:])
	l.offset += size
	if r == '\n' {
		l.pos.Line++
		l.pos.Column = 1
	} else {
		l.pos.Column++
	}
}

func isLetter(r rune) bool        { return r == '_' || unicode.IsLetter(r) }
func isDigit(r rune) bool         { return '0' <= r && r <= '9' }
func isLetterOrDigit(r rune) bool { return isLetter(r) || isDigit(r) }
