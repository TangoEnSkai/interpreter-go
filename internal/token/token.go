// Package token defines the lexical tokens of the Gopher language.
package token

import (
	"fmt"
	"strings"
)

// Type distinguishes the kinds of token. Its value is the token's spelling, or
// a description where the spelling varies, so it can be used in error messages.
type Type string

// Pos is a position in the source text. Lines and columns start at 1, and
// columns count characters rather than bytes.
type Pos struct {
	Line, Column int
}

func (p Pos) String() string { return fmt.Sprintf("%d:%d", p.Line, p.Column) }

// Token is one lexical element of a program.
type Token struct {
	Type Type
	// Literal is the source text of the token, with two exceptions: for
	// STRING it is the unescaped value, and for ILLEGAL it is an error message.
	Literal string
	Pos     Pos
}

// The token types.
const (
	ILLEGAL Type = "illegal token"
	EOF     Type = "end of input"

	// Identifiers and literals.
	IDENT  Type = "identifier"
	INT    Type = "integer"
	STRING Type = "string"

	// Operators.
	ASSIGN   Type = "="
	PLUS     Type = "+"
	MINUS    Type = "-"
	BANG     Type = "!"
	ASTERISK Type = "*"
	SLASH    Type = "/"
	PERCENT  Type = "%"

	LT    Type = "<"
	LE    Type = "<="
	GT    Type = ">"
	GE    Type = ">="
	EQ    Type = "=="
	NOTEQ Type = "!="
	AND   Type = "&&"
	OR    Type = "||"

	// Delimiters.
	COMMA     Type = ","
	COLON     Type = ":"
	SEMICOLON Type = ";"
	LPAREN    Type = "("
	RPAREN    Type = ")"
	LBRACE    Type = "{"
	RBRACE    Type = "}"
	LBRACKET  Type = "["
	RBRACKET  Type = "]"

	// Keywords.
	FUNCTION Type = "fn"
	LET      Type = "let"
	TRUE     Type = "true"
	FALSE    Type = "false"
	NULL     Type = "null"
	IF       Type = "if"
	ELSE     Type = "else"
	RETURN   Type = "return"
)

var keywords = map[string]Type{
	"fn":     FUNCTION,
	"let":    LET,
	"true":   TRUE,
	"false":  FALSE,
	"null":   NULL,
	"if":     IF,
	"else":   ELSE,
	"return": RETURN,
}

// LookupIdent returns the keyword type for ident, or IDENT if it is not a
// keyword.
func LookupIdent(ident string) Type {
	if t, ok := keywords[ident]; ok {
		return t
	}
	return IDENT
}

var quoter = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\t", `\t`, "\r", `\r`)

// Quote returns s as a Gopher string literal. Lexing the result yields s again.
func Quote(s string) string { return `"` + quoter.Replace(s) + `"` }
