// Package check finds mistakes in a program without running it.
package check

import "github.com/TangoEnSkai/interpreter-go/internal/ast"

// Undefined returns the names that are used in the program but defined nowhere,
// in source order. isBuiltin tells which names every program can use.
//
// A name counts as defined if any scope around its use contains a let statement
// or a parameter for it, even if the let statement comes later: a function can
// use names that are defined after it, as long as it is called late enough. What
// is returned is therefore always a mistake, but a program can still fail because
// it uses a name too early.
func Undefined(program *ast.Program, isBuiltin func(name string) bool) []*ast.Identifier {
	c := &checker{isBuiltin: isBuiltin}
	c.block(program.Statements, nil)
	return c.undefined
}

type checker struct {
	isBuiltin func(string) bool
	scope     *scope
	undefined []*ast.Identifier
}

// scope holds the names that a block or a function defines.
type scope struct {
	names map[string]bool
	outer *scope
}

func (c *checker) isDefined(name string) bool {
	for s := c.scope; s != nil; s = s.outer {
		if s.names[name] {
			return true
		}
	}
	return c.isBuiltin(name)
}

// block checks statements that have their own scope, which also contains the
// given parameters.
func (c *checker) block(statements []ast.Statement, parameters []*ast.Identifier) {
	s := &scope{names: map[string]bool{}, outer: c.scope}
	for _, parameter := range parameters {
		s.names[parameter.Name] = true
	}
	for _, statement := range statements {
		if let, ok := statement.(*ast.LetStatement); ok {
			s.names[let.Name.Name] = true
		}
	}

	c.scope = s
	for _, statement := range statements {
		switch statement := statement.(type) {
		case *ast.LetStatement:
			c.expression(statement.Value)
		case *ast.ReturnStatement:
			if statement.Value != nil {
				c.expression(statement.Value)
			}
		case *ast.ExpressionStatement:
			c.expression(statement.Value)
		}
	}
	c.scope = s.outer
}

func (c *checker) expression(e ast.Expression) {
	switch e := e.(type) {
	case *ast.Identifier:
		if !c.isDefined(e.Name) {
			c.undefined = append(c.undefined, e)
		}
	case *ast.ArrayLiteral:
		c.expressions(e.Elements)
	case *ast.HashLiteral:
		for _, pair := range e.Pairs {
			c.expression(pair.Key)
			c.expression(pair.Value)
		}
	case *ast.PrefixExpression:
		c.expression(e.Right)
	case *ast.InfixExpression:
		c.expression(e.Left)
		c.expression(e.Right)
	case *ast.IfExpression:
		c.expression(e.Condition)
		c.block(e.Consequence.Statements, nil)
		if e.Alternative != nil {
			c.block(e.Alternative.Statements, nil)
		}
	case *ast.FunctionLiteral:
		c.block(e.Body.Statements, e.Parameters)
	case *ast.CallExpression:
		c.expression(e.Function)
		c.expressions(e.Arguments)
	case *ast.IndexExpression:
		c.expression(e.Left)
		c.expression(e.Index)
	}
}

func (c *checker) expressions(list []ast.Expression) {
	for _, e := range list {
		c.expression(e)
	}
}
