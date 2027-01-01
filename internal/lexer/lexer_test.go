package lexer

import (
	"slices"
	"testing"

	"github.com/TangoEnSkai/interpreter-go/internal/token"
)

// lex returns every token of input except the final EOF.
func lex(input string) []token.Token {
	var toks []token.Token
	l := New(input, 1)
	for t := l.NextToken(); t.Type != token.EOF; t = l.NextToken() {
		toks = append(toks, t)
	}
	return toks
}

func TestNextToken(t *testing.T) {
	type tok struct {
		typ     token.Type
		literal string
	}
	tests := []struct {
		name, input string
		want        []tok
	}{
		{"empty", "", nil},
		{"let", "let five = 5;", []tok{
			{token.LET, "let"}, {token.IDENT, "five"}, {token.ASSIGN, "="}, {token.INT, "5"}, {token.SEMICOLON, ";"},
		}},
		{"keywords", "fn let true false null if else return", []tok{
			{token.FUNCTION, "fn"}, {token.LET, "let"}, {token.TRUE, "true"}, {token.FALSE, "false"},
			{token.NULL, "null"}, {token.IF, "if"}, {token.ELSE, "else"}, {token.RETURN, "return"},
		}},
		{"operators", "= + - ! * / % < <= > >= == != && ||", []tok{
			{token.ASSIGN, "="}, {token.PLUS, "+"}, {token.MINUS, "-"}, {token.BANG, "!"},
			{token.ASTERISK, "*"}, {token.SLASH, "/"}, {token.PERCENT, "%"},
			{token.LT, "<"}, {token.LE, "<="}, {token.GT, ">"}, {token.GE, ">="},
			{token.EQ, "=="}, {token.NOTEQ, "!="}, {token.AND, "&&"}, {token.OR, "||"},
		}},
		{"delimiters", ",:;(){}[]", []tok{
			{token.COMMA, ","}, {token.COLON, ":"}, {token.SEMICOLON, ";"}, {token.LPAREN, "("}, {token.RPAREN, ")"},
			{token.LBRACE, "{"}, {token.RBRACE, "}"}, {token.LBRACKET, "["}, {token.RBRACKET, "]"},
		}},
		{"operators without spaces", "a==b!=!c", []tok{
			{token.IDENT, "a"}, {token.EQ, "=="}, {token.IDENT, "b"}, {token.NOTEQ, "!="}, {token.BANG, "!"}, {token.IDENT, "c"},
		}},
		{"digits in identifiers", "x1 _a2b", []tok{{token.IDENT, "x1"}, {token.IDENT, "_a2b"}}},
		{"keyword prefix", "lettuce iffy", []tok{{token.IDENT, "lettuce"}, {token.IDENT, "iffy"}}},
		{"unicode identifiers", "변수 été", []tok{{token.IDENT, "변수"}, {token.IDENT, "été"}}},
		{"comments", "1 // one\n// two\n/ 2 // end", []tok{{token.INT, "1"}, {token.SLASH, "/"}, {token.INT, "2"}}},
		{"string", `"héllo wörld" ""`, []tok{{token.STRING, "héllo wörld"}, {token.STRING, ""}}},
		{"string escapes", `"a\n\t\r\"\\b"`, []tok{{token.STRING, "a\n\t\r\"\\b"}}},
		{"comment marker in string", `"// no"`, []tok{{token.STRING, "// no"}}},

		{"illegal character", "1 @ 2", []tok{{token.INT, "1"}, {token.ILLEGAL, "unexpected character '@'"}, {token.INT, "2"}}},
		{"single ampersand", "a & b", []tok{{token.IDENT, "a"}, {token.ILLEGAL, "unexpected character '&'"}, {token.IDENT, "b"}}},
		{"NUL does not end the input", "1\x002", []tok{{token.INT, "1"}, {token.ILLEGAL, `unexpected character '\x00'`}, {token.INT, "2"}}},
		{"invalid UTF-8", "\xff1", []tok{{token.ILLEGAL, "invalid UTF-8 encoding"}, {token.INT, "1"}}},
		{"invalid UTF-8 in string", "\"\xff\" 1", []tok{{token.ILLEGAL, "invalid UTF-8 encoding"}, {token.INT, "1"}}},
		{"replacement character is not an error", "\"\uFFFD\"", []tok{{token.STRING, "\uFFFD"}}},
		{"malformed number", "12ab 3", []tok{{token.ILLEGAL, "invalid number 12ab"}, {token.INT, "3"}}},
		{"unterminated string", "\"abc\n1", []tok{{token.ILLEGAL, "string is not terminated"}, {token.INT, "1"}}},
		{"unterminated string after backslash", `"abc\`, []tok{{token.ILLEGAL, "string is not terminated"}}},
		{"unknown escape", `"a\qb" 1`, []tok{{token.ILLEGAL, `unknown escape sequence \q`}, {token.INT, "1"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []tok
			for _, tk := range lex(tt.input) {
				got = append(got, tok{tk.Type, tk.Literal})
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("lex(%q)\n got %q\nwant %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestPositions(t *testing.T) {
	const input = "let é = 1;\n\t// comment\n  \"ab\" + x"
	want := []token.Pos{{Line: 1, Column: 1}, {Line: 1, Column: 5}, {Line: 1, Column: 7}, {Line: 1, Column: 9}, {Line: 1, Column: 10}, {Line: 3, Column: 3}, {Line: 3, Column: 8}, {Line: 3, Column: 10}}
	var got []token.Pos
	for _, tk := range lex(input) {
		got = append(got, tk.Pos)
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestEOFIsRepeated(t *testing.T) {
	l := New("x", 1)
	l.NextToken()
	for range 3 {
		if tk := l.NextToken(); tk.Type != token.EOF {
			t.Fatalf("got %q, want EOF", tk.Type)
		}
	}
}

func TestQuoteRoundTrip(t *testing.T) {
	for _, s := range []string{"", "plain", "a\"b\\c\n\t\r", "변수", "\x00"} {
		toks := lex(token.Quote(s))
		if len(toks) != 1 || toks[0].Type != token.STRING || toks[0].Literal != s {
			t.Errorf("lexing Quote(%q) = %v", s, toks)
		}
	}
}
