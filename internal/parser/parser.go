// Package parser builds the syntax tree of a Gopher program.
//
// Statements are parsed by recursive descent and expressions by precedence
// climbing (Pratt parsing).
package parser

import (
	"fmt"
	"strconv"

	"github.com/TangoEnSkai/interpreter-go/internal/ast"
	"github.com/TangoEnSkai/interpreter-go/internal/lexer"
	"github.com/TangoEnSkai/interpreter-go/internal/token"
)

const (
	// maxDepth limits how deeply a program may be nested. The parser and
	// everything that walks the tree are recursive, and a Go program cannot
	// recover from running out of stack.
	maxDepth = 10_000

	// maxErrors is the number of errors after which the parser gives up.
	maxErrors = 10
)

// Precedence levels, from loosest to tightest binding.
const (
	lowest int = iota
	or
	and
	equality
	comparison
	sum
	product
	prefix
	postfix
)

var precedences = map[token.Type]int{
	token.OR:       or,
	token.AND:      and,
	token.EQ:       equality,
	token.NOTEQ:    equality,
	token.LT:       comparison,
	token.LE:       comparison,
	token.GT:       comparison,
	token.GE:       comparison,
	token.PLUS:     sum,
	token.MINUS:    sum,
	token.ASTERISK: product,
	token.SLASH:    product,
	token.PERCENT:  product,
	token.LPAREN:   postfix,
	token.LBRACKET: postfix,
}

// Parse parses a program. If the source has syntax errors, the returned error
// is a *SyntaxError.
func Parse(src string) (*ast.Program, error) { return ParseFrom(src, 1) }

// ParseFrom is like Parse for a program that continues a longer text. The first
// line of src has the given number.
func ParseFrom(src string, line int) (*ast.Program, error) {
	p := &parser{lex: lexer.New(src, line)}
	p.next()

	program := &ast.Program{Statements: p.parseStatements(token.EOF)}
	if len(p.errors) > 0 {
		return nil, &SyntaxError{Errors: p.errors, Incomplete: p.incomplete}
	}
	return program, nil
}

type parser struct {
	lex     *lexer.Lexer
	tok     token.Token // the next token, not consumed yet
	prevEnd int         // line of the most recently consumed token
	count   int         // number of tokens consumed

	// depth is the current nesting of statements and expressions.
	depth int
	// bracketed is true directly inside ( ), [ ] or a hash literal. There a
	// newline cannot end a statement, so expressions may span lines freely.
	bracketed bool
	// loop is true in a statement that starts like a loop in other languages.
	loop bool

	errors     []*Error
	incomplete bool // the first error is that the input ended too early
}

// bailout is the panic value that unwinds the parser from a syntax error to the
// enclosing statement. It never leaves this package.
type bailout struct{}

// fail records an error and abandons the current statement.
func (p *parser) fail(pos token.Pos, format string, args ...any) {
	p.failWith(&Error{Pos: pos, Msg: fmt.Sprintf(format, args...)})
}

func (p *parser) failWith(err *Error) {
	if len(p.errors) < maxErrors {
		p.errors = append(p.errors, err)
	}
	panic(bailout{})
}

// failExpected reports that the next token is not what the grammar requires. The
// hint is for the case that the token is =, and can be empty.
func (p *parser) failExpected(want, assignHint string) {
	found := string(p.tok.Type)
	switch p.tok.Type {
	case token.EOF:
		if len(p.errors) == 0 {
			p.incomplete = true
		}
	case token.ILLEGAL:
		p.fail(p.tok.Pos, "%s", p.tok.Literal)
	case token.IDENT, token.INT:
		found = p.tok.Literal
	}
	err := &Error{Pos: p.tok.Pos, Msg: fmt.Sprintf("expected %s, found %s", want, found)}
	switch {
	case p.loop:
		err.Hint = "there are no loops. A function repeats something by calling itself."
	case p.tok.Type == token.ASSIGN:
		err.Hint = assignHint
	}
	p.failWith(err)
}

// assignHint returns what to do instead of assigning something to the statement.
func assignHint(stmt ast.Statement) string {
	if stmt, ok := stmt.(*ast.ExpressionStatement); ok {
		switch target := stmt.Value.(type) {
		case *ast.Identifier:
			return fmt.Sprintf("to define a name, write let %s = ...", target.Name)
		case *ast.IndexExpression:
			return "values never change. set(hash, key, x) returns a new hash."
		}
	}
	return ""
}

// next consumes a token and returns it.
func (p *parser) next() token.Token {
	tok := p.tok
	p.prevEnd = tok.Pos.Line // no token spans lines
	p.count++
	p.tok = p.lex.NextToken()
	return tok
}

func (p *parser) expect(t token.Type) token.Token {
	if p.tok.Type != t {
		hint := ""
		if t == token.RPAREN { // if (x = 1)
			hint = "to compare two values, use ==."
		}
		p.failExpected(string(t), hint)
	}
	return p.next()
}

func (p *parser) accept(t token.Type) bool {
	if p.tok.Type != t {
		return false
	}
	p.next()
	return true
}

// onNewLine reports whether a newline separates the next token from the
// previous one, in a place where that ends a statement.
func (p *parser) onNewLine() bool { return !p.bracketed && p.tok.Pos.Line > p.prevEnd }

// enter counts one level of nesting. The caller must undo it with p.depth--;
// after an error, parseStatement restores the depth instead.
func (p *parser) enter() {
	p.depth++
	if p.depth > maxDepth {
		p.fail(p.tok.Pos, "program is nested too deeply")
	}
}

// within runs parse with the given newline handling.
func (p *parser) within(bracketed bool, parse func()) {
	saved := p.bracketed
	p.bracketed = bracketed
	parse()
	p.bracketed = saved
}

// parseStatements parses statements up to, but not including, the end token.
func (p *parser) parseStatements(end token.Type) []ast.Statement {
	var stmts []ast.Statement
	for p.tok.Type != end && p.tok.Type != token.EOF && len(p.errors) < maxErrors {
		if stmt := p.parseStatement(end); stmt != nil {
			stmts = append(stmts, stmt)
		}
	}
	return stmts
}

// parseStatement parses one statement and its terminator. It returns nil for an
// empty statement, and after a syntax error, in which case the parser is
// positioned at the start of the next statement.
func (p *parser) parseStatement(end token.Type) (stmt ast.Statement) {
	depth, bracketed, loop, start := p.depth, p.bracketed, p.loop, p.count
	p.loop = p.tok.Type == token.IDENT && (p.tok.Literal == "for" || p.tok.Literal == "while")
	defer func() {
		switch r := recover(); r.(type) {
		case nil:
		case bailout:
			stmt = nil
			p.depth, p.bracketed = depth, bracketed
			p.synchronize(end, start)
		default:
			panic(r)
		}
		p.loop = loop
	}()

	switch p.tok.Type {
	case token.SEMICOLON:
		p.next()
		return nil
	case token.LET:
		let := &ast.LetStatement{Let: p.next().Pos}
		let.Name = p.parseIdentifier()
		p.expect(token.ASSIGN)
		let.Value = p.parseExpression(lowest)
		stmt = let
	case token.RETURN:
		ret := &ast.ReturnStatement{Return: p.next().Pos}
		if !p.atStatementEnd() {
			ret.Value = p.parseExpression(lowest)
		}
		stmt = ret
	default:
		stmt = &ast.ExpressionStatement{Value: p.parseExpression(lowest)}
	}

	if !p.accept(token.SEMICOLON) && !p.atStatementEnd() {
		p.failExpected("; or a new line", assignHint(stmt))
	}
	return stmt
}

func (p *parser) atStatementEnd() bool {
	switch p.tok.Type {
	case token.SEMICOLON, token.RBRACE, token.EOF:
		return true
	}
	return p.onNewLine()
}

// synchronize skips to the start of the next statement after a syntax error, so
// that one mistake is reported once. start is the token count at the beginning
// of the failed statement; at least one token is consumed from there, which
// guarantees that the parser makes progress.
func (p *parser) synchronize(end token.Type, start int) {
	open := 0 // braces opened while skipping
	for p.tok.Type != token.EOF {
		if open == 0 && p.count > start && p.onNewLine() {
			return
		}
		switch p.tok.Type {
		case token.LBRACE:
			open++
		case token.RBRACE:
			if open == 0 && end == token.RBRACE {
				return // closes the block we are in
			}
			open = max(open-1, 0)
		case token.SEMICOLON:
			if open == 0 && !p.loop { // for (let i = 0; i < 3; i = i + 1)
				p.next()
				return
			}
		}
		p.next()
	}
}

func (p *parser) parseIdentifier() *ast.Identifier {
	tok := p.expect(token.IDENT)
	return &ast.Identifier{NamePos: tok.Pos, Name: tok.Literal}
}

// parseExpression parses an expression whose operators all bind tighter than
// precedence.
func (p *parser) parseExpression(precedence int) ast.Expression {
	depth := p.depth
	p.enter()
	left := p.parseOperand()
	for !p.onNewLine() && precedences[p.tok.Type] > precedence {
		p.enter() // a chain of operators nests to the left
		switch p.tok.Type {
		case token.LPAREN:
			left = p.parseCall(left)
		case token.LBRACKET:
			left = p.parseIndex(left)
		default:
			op := p.next()
			left = &ast.InfixExpression{
				Left:     left,
				OpPos:    op.Pos,
				Operator: op.Type,
				Right:    p.parseExpression(precedences[op.Type]),
			}
		}
	}
	p.depth = depth
	return left
}

// parseOperand parses what an expression can start with.
func (p *parser) parseOperand() ast.Expression {
	switch tok := p.tok; tok.Type {
	case token.IDENT:
		return p.parseIdentifier()
	case token.INT:
		p.next()
		value, err := strconv.ParseInt(tok.Literal, 10, 64)
		if err != nil {
			p.fail(tok.Pos, "integer %s is too large", tok.Literal)
		}
		return &ast.IntegerLiteral{ValuePos: tok.Pos, Value: value}
	case token.STRING:
		p.next()
		return &ast.StringLiteral{ValuePos: tok.Pos, Value: tok.Literal}
	case token.TRUE, token.FALSE:
		p.next()
		return &ast.BooleanLiteral{ValuePos: tok.Pos, Value: tok.Type == token.TRUE}
	case token.NULL:
		p.next()
		return &ast.NullLiteral{ValuePos: tok.Pos}
	case token.BANG, token.MINUS:
		p.next()
		return &ast.PrefixExpression{OpPos: tok.Pos, Operator: tok.Type, Right: p.parseExpression(prefix)}
	case token.LPAREN:
		return p.parseParenthesized()
	case token.LBRACKET:
		return &ast.ArrayLiteral{Lbracket: tok.Pos, Elements: p.parseExpressions(token.LBRACKET, token.RBRACKET)}
	case token.LBRACE:
		return p.parseHash()
	case token.IF:
		return p.parseIf()
	case token.FUNCTION:
		return p.parseFunction()
	}
	p.failExpected("an expression", "")
	return nil
}

func (p *parser) parseParenthesized() (expr ast.Expression) {
	p.within(true, func() {
		p.expect(token.LPAREN)
		expr = p.parseExpression(lowest)
		p.expect(token.RPAREN)
	})
	return expr
}

// parseList parses items separated by commas, with an optional trailing comma,
// between the open and end tokens.
func (p *parser) parseList(open, end token.Type, item func()) {
	p.within(true, func() {
		p.expect(open)
		for !p.accept(end) {
			item()
			if !p.accept(token.COMMA) && p.tok.Type != end {
				p.failExpected(", or "+string(end), "")
			}
		}
	})
}

func (p *parser) parseExpressions(open, end token.Type) []ast.Expression {
	var exprs []ast.Expression
	p.parseList(open, end, func() { exprs = append(exprs, p.parseExpression(lowest)) })
	return exprs
}

func (p *parser) parseHash() ast.Expression {
	hash := &ast.HashLiteral{Lbrace: p.tok.Pos}
	p.parseList(token.LBRACE, token.RBRACE, func() {
		key := p.parseExpression(lowest)
		p.expect(token.COLON)
		hash.Pairs = append(hash.Pairs, ast.HashPair{Key: key, Value: p.parseExpression(lowest)})
	})
	return hash
}

func (p *parser) parseCall(function ast.Expression) ast.Expression {
	pos := p.tok.Pos
	return &ast.CallExpression{Function: function, Lparen: pos, Arguments: p.parseExpressions(token.LPAREN, token.RPAREN)}
}

func (p *parser) parseIndex(left ast.Expression) ast.Expression {
	index := &ast.IndexExpression{Left: left, Lbracket: p.tok.Pos}
	p.within(true, func() {
		p.expect(token.LBRACKET)
		index.Index = p.parseExpression(lowest)
		p.expect(token.RBRACKET)
	})
	return index
}

func (p *parser) parseIf() ast.Expression {
	expr := &ast.IfExpression{If: p.expect(token.IF).Pos}
	expr.Condition = p.parseParenthesized()
	expr.Consequence = p.parseBlock()
	if !p.accept(token.ELSE) {
		return expr
	}
	if p.tok.Type != token.IF {
		expr.Alternative = p.parseBlock()
		return expr
	}
	// "else if" is short for an else block that contains only the second if.
	p.enter()
	pos := p.tok.Pos
	expr.Alternative = &ast.BlockStatement{
		Lbrace:     pos,
		Statements: []ast.Statement{&ast.ExpressionStatement{Value: p.parseIf()}},
	}
	p.depth--
	return expr
}

func (p *parser) parseFunction() ast.Expression {
	fn := &ast.FunctionLiteral{Fn: p.expect(token.FUNCTION).Pos}
	seen := map[string]bool{}
	p.parseList(token.LPAREN, token.RPAREN, func() {
		param := p.parseIdentifier()
		if seen[param.Name] {
			p.fail(param.NamePos, "duplicate parameter %s", param.Name)
		}
		seen[param.Name] = true
		fn.Parameters = append(fn.Parameters, param)
	})
	fn.Body = p.parseBlock()
	return fn
}

func (p *parser) parseBlock() *ast.BlockStatement {
	p.enter()
	block := &ast.BlockStatement{}
	p.within(false, func() {
		block.Lbrace = p.expect(token.LBRACE).Pos
		block.Statements = p.parseStatements(token.RBRACE)
		p.expect(token.RBRACE)
	})
	p.depth--
	return block
}
