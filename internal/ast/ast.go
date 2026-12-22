// Package ast defines the syntax tree of a Gopher program.
//
// For example, the program
//
//	let x = 1 + y;
//
// is represented as
//
//	Program
//	└── LetStatement
//	    ├── Name: Identifier x
//	    └── Value: InfixExpression +
//	        ├── Left: IntegerLiteral 1
//	        └── Right: Identifier y
package ast

import (
	"strconv"
	"strings"

	"github.com/TangoEnSkai/interpreter-go/internal/token"
)

// Node is implemented by every node of the tree.
type Node interface {
	// Pos returns the position that an error about this node should point to.
	Pos() token.Pos
	// String returns the node as source text. Operators are fully
	// parenthesised, so the text shows how the program was parsed, and parsing
	// it again produces an equal tree.
	String() string
}

// Statement is a node that does not produce a value.
type Statement interface {
	Node
	statementNode() // keeps expressions from being used as statements
}

// Expression is a node that produces a value.
type Expression interface {
	Node
	expressionNode() // keeps statements from being used as expressions
}

// Program is the root of the tree.
type Program struct {
	Statements []Statement
}

// Pos returns the position of the first statement.
func (p *Program) Pos() token.Pos {
	if len(p.Statements) == 0 {
		return token.Pos{Line: 1, Column: 1}
	}
	return p.Statements[0].Pos()
}

func (p *Program) String() string { return join(p.Statements, "\n") }

// Statements.
type (
	// LetStatement binds a value to a name: let Name = Value;
	LetStatement struct {
		Let   token.Pos
		Name  *Identifier
		Value Expression
	}

	// ReturnStatement leaves the enclosing function: return Value;
	ReturnStatement struct {
		Return token.Pos
		Value  Expression // nil if absent
	}

	// ExpressionStatement evaluates an expression: Value;
	ExpressionStatement struct {
		Value Expression
	}

	// BlockStatement is a sequence of statements in braces.
	BlockStatement struct {
		Lbrace     token.Pos
		Statements []Statement
	}
)

func (*LetStatement) statementNode()        {}
func (*ReturnStatement) statementNode()     {}
func (*ExpressionStatement) statementNode() {}
func (*BlockStatement) statementNode()      {}

// Pos implements Node.
func (s *LetStatement) Pos() token.Pos { return s.Let }

// Pos implements Node.
func (s *ReturnStatement) Pos() token.Pos { return s.Return }

// Pos implements Node.
func (s *ExpressionStatement) Pos() token.Pos { return s.Value.Pos() }

// Pos implements Node.
func (s *BlockStatement) Pos() token.Pos { return s.Lbrace }

func (s *LetStatement) String() string {
	return "let " + s.Name.String() + " = " + s.Value.String() + ";"
}

func (s *ReturnStatement) String() string {
	if s.Value == nil {
		return "return;"
	}
	return "return " + s.Value.String() + ";"
}

func (s *ExpressionStatement) String() string { return s.Value.String() + ";" }

func (s *BlockStatement) String() string {
	if len(s.Statements) == 0 {
		return "{ }"
	}
	return "{ " + join(s.Statements, " ") + " }"
}

// Expressions.
type (
	// Identifier is a name.
	Identifier struct {
		NamePos token.Pos
		Name    string
	}

	// IntegerLiteral is an integer such as 42.
	IntegerLiteral struct {
		ValuePos token.Pos
		Value    int64
	}

	// BooleanLiteral is true or false.
	BooleanLiteral struct {
		ValuePos token.Pos
		Value    bool
	}

	// NullLiteral is null.
	NullLiteral struct {
		ValuePos token.Pos
	}

	// StringLiteral is a string; Value has its escape sequences resolved.
	StringLiteral struct {
		ValuePos token.Pos
		Value    string
	}

	// ArrayLiteral is a list of elements in brackets.
	ArrayLiteral struct {
		Lbracket token.Pos
		Elements []Expression
	}

	// HashLiteral is a list of key-value pairs in braces, in source order.
	HashLiteral struct {
		Lbrace token.Pos
		Pairs  []HashPair
	}

	// HashPair is one entry of a HashLiteral.
	HashPair struct {
		Key, Value Expression
	}

	// PrefixExpression is a unary operator applied to an operand.
	PrefixExpression struct {
		OpPos    token.Pos
		Operator token.Type
		Right    Expression
	}

	// InfixExpression is a binary operator applied to two operands.
	InfixExpression struct {
		Left     Expression
		OpPos    token.Pos
		Operator token.Type
		Right    Expression
	}

	// IfExpression chooses between two blocks.
	IfExpression struct {
		If          token.Pos
		Condition   Expression
		Consequence *BlockStatement
		Alternative *BlockStatement // nil if there is no else
	}

	// FunctionLiteral is a function value.
	FunctionLiteral struct {
		Fn         token.Pos
		Parameters []*Identifier
		Body       *BlockStatement
	}

	// CallExpression calls a function.
	CallExpression struct {
		Function  Expression
		Lparen    token.Pos
		Arguments []Expression
	}

	// IndexExpression selects an element of an array, a hash or a string.
	IndexExpression struct {
		Left     Expression
		Lbracket token.Pos
		Index    Expression
	}
)

func (*Identifier) expressionNode()       {}
func (*IntegerLiteral) expressionNode()   {}
func (*BooleanLiteral) expressionNode()   {}
func (*NullLiteral) expressionNode()      {}
func (*StringLiteral) expressionNode()    {}
func (*ArrayLiteral) expressionNode()     {}
func (*HashLiteral) expressionNode()      {}
func (*PrefixExpression) expressionNode() {}
func (*InfixExpression) expressionNode()  {}
func (*IfExpression) expressionNode()     {}
func (*FunctionLiteral) expressionNode()  {}
func (*CallExpression) expressionNode()   {}
func (*IndexExpression) expressionNode()  {}

// Pos implements Node.
func (e *Identifier) Pos() token.Pos { return e.NamePos }

// Pos implements Node.
func (e *IntegerLiteral) Pos() token.Pos { return e.ValuePos }

// Pos implements Node.
func (e *BooleanLiteral) Pos() token.Pos { return e.ValuePos }

// Pos implements Node.
func (e *NullLiteral) Pos() token.Pos { return e.ValuePos }

// Pos implements Node.
func (e *StringLiteral) Pos() token.Pos { return e.ValuePos }

// Pos implements Node.
func (e *ArrayLiteral) Pos() token.Pos { return e.Lbracket }

// Pos implements Node.
func (e *HashLiteral) Pos() token.Pos { return e.Lbrace }

// Pos implements Node.
func (e *PrefixExpression) Pos() token.Pos { return e.OpPos }

// Pos returns the position of the operator.
func (e *InfixExpression) Pos() token.Pos { return e.OpPos }

// Pos implements Node.
func (e *IfExpression) Pos() token.Pos { return e.If }

// Pos implements Node.
func (e *FunctionLiteral) Pos() token.Pos { return e.Fn }

// Pos returns the position of the opening parenthesis.
func (e *CallExpression) Pos() token.Pos { return e.Lparen }

// Pos returns the position of the opening bracket.
func (e *IndexExpression) Pos() token.Pos { return e.Lbracket }

func (e *Identifier) String() string     { return e.Name }
func (e *IntegerLiteral) String() string { return strconv.FormatInt(e.Value, 10) }
func (e *BooleanLiteral) String() string { return strconv.FormatBool(e.Value) }
func (e *NullLiteral) String() string    { return "null" }
func (e *StringLiteral) String() string  { return token.Quote(e.Value) }
func (e *ArrayLiteral) String() string   { return "[" + join(e.Elements, ", ") + "]" }
func (e *HashLiteral) String() string    { return "{" + join(e.Pairs, ", ") + "}" }
func (p HashPair) String() string        { return p.Key.String() + ": " + p.Value.String() }

func (e *PrefixExpression) String() string {
	return "(" + string(e.Operator) + e.Right.String() + ")"
}

func (e *InfixExpression) String() string {
	return "(" + e.Left.String() + " " + string(e.Operator) + " " + e.Right.String() + ")"
}

func (e *IfExpression) String() string {
	s := "if (" + e.Condition.String() + ") " + e.Consequence.String()
	if e.Alternative != nil {
		s += " else " + e.Alternative.String()
	}
	return s
}

func (e *FunctionLiteral) String() string {
	return "fn(" + join(e.Parameters, ", ") + ") " + e.Body.String()
}

func (e *CallExpression) String() string {
	return e.Function.String() + "(" + join(e.Arguments, ", ") + ")"
}

func (e *IndexExpression) String() string {
	return e.Left.String() + "[" + e.Index.String() + "]"
}

func join[T interface{ String() string }](items []T, sep string) string {
	parts := make([]string, len(items))
	for i, item := range items {
		parts[i] = item.String()
	}
	return strings.Join(parts, sep)
}
