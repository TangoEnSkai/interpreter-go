// Package evaluator runs Gopher programs by walking their syntax tree.
package evaluator

import (
	"errors"
	"fmt"
	"io"
	"sync/atomic"

	"github.com/TangoEnSkai/interpreter-go/internal/ast"
	"github.com/TangoEnSkai/interpreter-go/internal/object"
	"github.com/TangoEnSkai/interpreter-go/internal/token"
)

const (
	// maxDepth limits the nesting of evaluations, and with it the recursion of
	// Gopher functions. Without it, runaway recursion would exhaust the Go
	// stack, which kills the process and cannot be recovered from.
	maxDepth = 100_000

	// maxStringLen limits the size of strings, in bytes. A few dozen
	// concatenations are otherwise enough to use up all memory.
	maxStringLen = 1 << 24
)

// Error is a problem that occurred while running a program.
type Error struct {
	Pos token.Pos
	Err error
	// Calls lists the calls that were active, the latest first.
	Calls []Call
}

// Call is a call of a function that is written in Gopher.
type Call struct {
	Name string // as it is written in the call, or "" for other expressions
	Pos  token.Pos
	// Replaced counts the calls between this one and the next one in the list.
	// They are not known anymore, because tail calls have replaced them.
	Replaced int
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %v", e.Pos, e.Err) }

// Unwrap returns the underlying error.
func (e *Error) Unwrap() error { return e.Err }

func errorAt(n ast.Node, format string, args ...any) error {
	return &Error{Pos: n.Pos(), Err: fmt.Errorf(format, args...)}
}

// returnSignal carries the value of a return statement up to the enclosing
// function call. It travels as an error so that every expression the return is
// nested in is abandoned, as in 1 + if (x) { return 2 }.
type returnSignal struct{ value object.Object }

func (*returnSignal) Error() string { return "return outside of a function" }

// tailCall is a call whose value is the result of the function that contains it.
// It takes the place of that value until the function has ended, and only then
// apply makes the call. A program can therefore repeat something by recursion
// without using up the stack. Only code that asks for it, with the parameter
// tail, has to expect a tailCall as a value.
type tailCall struct {
	expr *ast.CallExpression
	fn   *object.Function
	args []object.Object
}

// Type implements object.Object.
func (*tailCall) Type() object.Type { return "call" }

// Evaluator runs programs. It is not safe for concurrent use.
type Evaluator struct {
	// MaxSteps, if positive, limits the number of evaluation steps.
	MaxSteps int

	out         io.Writer
	steps       int
	depth       int
	interrupted atomic.Bool
}

// New returns an Evaluator for programs that print to out.
func New(out io.Writer) *Evaluator { return &Evaluator{out: out} }

// Interrupt ends the program that is running with an error. Unlike the other
// methods, it can be called at any time and from any goroutine.
func (e *Evaluator) Interrupt() { e.interrupted.Store(true) }

// Run executes a program in env and returns the value of its last statement. A
// return statement outside of any function ends the program. Errors in the
// program are reported as an *Error.
func (e *Evaluator) Run(program *ast.Program, env *object.Environment) (object.Object, error) {
	e.interrupted.Store(false)
	value, err := result(e.evalStatements(program.Statements, env, false))
	if call, ok := value.(*tailCall); ok { // return f(x)
		return e.apply(call.expr, call.fn, call.args)
	}
	return value, err
}

// result turns a pending return into the value it returns.
func result(value object.Object, err error) (object.Object, error) {
	var ret *returnSignal
	if errors.As(err, &ret) {
		return ret.value, nil
	}
	return value, err
}

// evalStatements evaluates statements in env. The result is the value of the
// last one if it is an expression, and null otherwise. tail tells whether that is
// also the result of a function.
func (e *Evaluator) evalStatements(stmts []ast.Statement, env *object.Environment, tail bool) (object.Object, error) {
	var last object.Object = object.Null{}
	for i, stmt := range stmts {
		last = object.Null{}
		switch stmt := stmt.(type) {
		case *ast.LetStatement:
			value, err := e.eval(stmt.Value, env)
			if err != nil {
				return nil, err
			}
			env.Set(stmt.Name.Name, value)
		case *ast.ReturnStatement:
			var value object.Object = object.Null{}
			if stmt.Value != nil {
				var err error
				if value, err = e.evalTail(stmt.Value, env, true); err != nil {
					return nil, err
				}
			}
			return nil, &returnSignal{value}
		case *ast.ExpressionStatement:
			value, err := e.evalTail(stmt.Value, env, tail && i == len(stmts)-1)
			if err != nil {
				return nil, err
			}
			last = value
		default:
			return nil, errorAt(stmt, "internal error: unknown statement %T", stmt)
		}
	}
	return last, nil
}

// eval evaluates an expression.
func (e *Evaluator) eval(expr ast.Expression, env *object.Environment) (object.Object, error) {
	return e.evalTail(expr, env, false)
}

// evalTail evaluates an expression, unless a limit is reached or the program was
// interrupted. If tail is set, the value is the result of a function, and can be
// a tailCall.
func (e *Evaluator) evalTail(expr ast.Expression, env *object.Environment, tail bool) (object.Object, error) {
	if e.depth >= maxDepth {
		return nil, errorAt(expr, "stack overflow: too many nested function calls")
	}
	e.steps++
	if e.MaxSteps > 0 && e.steps > e.MaxSteps {
		return nil, errorAt(expr, "step limit exceeded")
	}
	if e.interrupted.Load() {
		return nil, errorAt(expr, "interrupted")
	}
	e.depth++
	value, err := e.evalExpression(expr, env, tail)
	e.depth--
	return value, err
}

func (e *Evaluator) evalExpression(expr ast.Expression, env *object.Environment, tail bool) (object.Object, error) {
	switch expr := expr.(type) {
	case *ast.IntegerLiteral:
		return object.Integer(expr.Value), nil
	case *ast.BooleanLiteral:
		return object.Boolean(expr.Value), nil
	case *ast.StringLiteral:
		return object.String(expr.Value), nil
	case *ast.NullLiteral:
		return object.Null{}, nil
	case *ast.FunctionLiteral:
		return &object.Function{Literal: expr, Env: env}, nil
	case *ast.Identifier:
		if value, ok := env.Get(expr.Name); ok {
			return value, nil
		}
		if builtin, ok := builtins[expr.Name]; ok {
			return builtin, nil
		}
		return nil, errorAt(expr, "undefined name %s", expr.Name)
	case *ast.ArrayLiteral:
		elements, err := e.evalAll(expr.Elements, env)
		if err != nil {
			return nil, err
		}
		return &object.Array{Elements: elements}, nil
	case *ast.HashLiteral:
		return e.evalHash(expr, env)
	case *ast.PrefixExpression:
		return e.evalPrefix(expr, env)
	case *ast.InfixExpression:
		return e.evalInfix(expr, env)
	case *ast.IfExpression:
		return e.evalIf(expr, env, tail)
	case *ast.CallExpression:
		return e.evalCall(expr, env, tail)
	case *ast.IndexExpression:
		return e.evalIndex(expr, env)
	}
	return nil, errorAt(expr, "internal error: unknown expression %T", expr)
}

// evalAll evaluates expressions from left to right.
func (e *Evaluator) evalAll(exprs []ast.Expression, env *object.Environment) ([]object.Object, error) {
	values := make([]object.Object, len(exprs))
	for i, expr := range exprs {
		value, err := e.eval(expr, env)
		if err != nil {
			return nil, err
		}
		values[i] = value
	}
	return values, nil
}

func (e *Evaluator) evalHash(expr *ast.HashLiteral, env *object.Environment) (object.Object, error) {
	hash := object.NewHash()
	for _, pair := range expr.Pairs {
		key, err := e.eval(pair.Key, env)
		if err != nil {
			return nil, err
		}
		if !object.IsScalar(key) {
			return nil, errorAt(pair.Key, "%s cannot be a hash key", key.Type())
		}
		value, err := e.eval(pair.Value, env)
		if err != nil {
			return nil, err
		}
		hash = hash.Set(key, value)
	}
	return hash, nil
}

func (e *Evaluator) evalPrefix(expr *ast.PrefixExpression, env *object.Environment) (object.Object, error) {
	right, err := e.eval(expr.Right, env)
	if err != nil {
		return nil, err
	}
	switch expr.Operator {
	case token.BANG:
		return object.Boolean(!object.Truthy(right)), nil
	case token.MINUS:
		if n, ok := right.(object.Integer); ok {
			return -n, nil
		}
	}
	return nil, errorAt(expr, "operator %s is not defined for %s", expr.Operator, right.Type())
}

func (e *Evaluator) evalInfix(expr *ast.InfixExpression, env *object.Environment) (object.Object, error) {
	left, err := e.eval(expr.Left, env)
	if err != nil {
		return nil, err
	}

	// && and || evaluate the right side only if it can affect the result.
	switch expr.Operator {
	case token.AND, token.OR:
		if object.Truthy(left) == (expr.Operator == token.OR) {
			return object.Boolean(expr.Operator == token.OR), nil
		}
		right, err := e.eval(expr.Right, env)
		if err != nil {
			return nil, err
		}
		return object.Boolean(object.Truthy(right)), nil
	}

	right, err := e.eval(expr.Right, env)
	if err != nil {
		return nil, err
	}

	switch expr.Operator {
	case token.EQ, token.NOTEQ:
		equal, ok := equals(left, right)
		if !ok {
			return nil, errorAt(expr, "cannot compare %s and %s", left.Type(), right.Type())
		}
		return object.Boolean(equal == (expr.Operator == token.EQ)), nil
	}

	var value object.Object
	switch l := left.(type) {
	case object.Integer:
		if r, ok := right.(object.Integer); ok {
			value, err = integerInfix(expr, l, r)
		}
	case object.String:
		if r, ok := right.(object.String); ok {
			value, err = stringInfix(expr, l, r)
		}
	}
	if value == nil && err == nil {
		err = errorAt(expr, "operator %s is not defined for %s and %s", expr.Operator, left.Type(), right.Type())
	}
	return value, err
}

// equals compares two values. Values of different types are never equal. ok is
// false if the comparison is not defined, which is the case for two compound
// values.
func equals(a, b object.Object) (equal, ok bool) {
	if !object.IsScalar(a) && !object.IsScalar(b) {
		return false, false
	}
	return a == b, true
}

// integerInfix applies an arithmetic operator or a comparison. Arithmetic wraps
// around on overflow. The result is nil if the operator is not defined.
func integerInfix(expr *ast.InfixExpression, l, r object.Integer) (object.Object, error) {
	switch expr.Operator {
	case token.PLUS:
		return l + r, nil
	case token.MINUS:
		return l - r, nil
	case token.ASTERISK:
		return l * r, nil
	case token.SLASH, token.PERCENT:
		if r == 0 {
			return nil, errorAt(expr, "division by zero")
		}
		if expr.Operator == token.SLASH {
			return l / r, nil
		}
		return l % r, nil
	}
	return compare(expr.Operator, l, r), nil
}

func stringInfix(expr *ast.InfixExpression, l, r object.String) (object.Object, error) {
	if expr.Operator == token.PLUS {
		if len(l)+len(r) > maxStringLen {
			return nil, errorAt(expr, "string is too long")
		}
		return l + r, nil
	}
	return compare(expr.Operator, l, r), nil
}

// compare applies an ordering operator, or returns nil for other operators.
func compare[T object.Integer | object.String](op token.Type, l, r T) object.Object {
	switch op {
	case token.LT:
		return object.Boolean(l < r)
	case token.LE:
		return object.Boolean(l <= r)
	case token.GT:
		return object.Boolean(l > r)
	case token.GE:
		return object.Boolean(l >= r)
	}
	return nil
}

func (e *Evaluator) evalIf(expr *ast.IfExpression, env *object.Environment, tail bool) (object.Object, error) {
	condition, err := e.eval(expr.Condition, env)
	if err != nil {
		return nil, err
	}
	block := expr.Consequence
	if !object.Truthy(condition) {
		block = expr.Alternative
	}
	if block == nil {
		return object.Null{}, nil
	}
	return e.evalStatements(block.Statements, object.NewEnvironment(env), tail)
}

func (e *Evaluator) evalCall(expr *ast.CallExpression, env *object.Environment, tail bool) (object.Object, error) {
	callee, err := e.eval(expr.Function, env)
	if err != nil {
		return nil, err
	}
	args, err := e.evalAll(expr.Arguments, env)
	if err != nil {
		return nil, err
	}

	switch fn := callee.(type) {
	case *object.Builtin:
		value, err := fn.Fn(e.out, args)
		if err != nil {
			return nil, &Error{Pos: expr.Pos(), Err: fmt.Errorf("%s: %w", fn.Name, err)}
		}
		return value, nil
	case *object.Function:
		params := fn.Literal.Parameters
		if len(args) != len(params) {
			return nil, errorAt(expr, "wrong number of arguments: want %d, got %d", len(params), len(args))
		}
		if tail {
			return &tailCall{expr, fn, args}, nil
		}
		return e.apply(expr, fn, args)
	}
	return nil, errorAt(expr, "%s is not a function", callee.Type())
}

// apply makes the call expr of a function, and then the one that is the result of
// that function, if any, and so on. The number of arguments has to be right.
func (e *Evaluator) apply(expr *ast.CallExpression, fn *object.Function, args []object.Object) (object.Object, error) {
	latest := expr
	for tailCalls := 0; ; tailCalls++ {
		scope := object.NewEnvironment(fn.Env)
		for i, param := range fn.Literal.Parameters {
			scope.Set(param.Name, args[i])
		}
		value, err := result(e.evalStatements(fn.Literal.Body.Statements, scope, true))
		var evalErr *Error
		if errors.As(err, &evalErr) {
			if tailCalls > 0 {
				evalErr.Calls = append(evalErr.Calls, newCall(latest, tailCalls-1))
			}
			evalErr.Calls = append(evalErr.Calls, newCall(expr, 0))
		}
		call, ok := value.(*tailCall)
		if err != nil || !ok {
			return value, err
		}
		latest, fn, args = call.expr, call.fn, call.args
	}
}

func newCall(expr *ast.CallExpression, replaced int) Call {
	call := Call{Pos: expr.Pos(), Replaced: replaced}
	if name, ok := expr.Function.(*ast.Identifier); ok {
		call.Name = name.Name
	}
	return call
}

// evalIndex evaluates left[index]. A missing element is null.
func (e *Evaluator) evalIndex(expr *ast.IndexExpression, env *object.Environment) (object.Object, error) {
	left, err := e.eval(expr.Left, env)
	if err != nil {
		return nil, err
	}
	index, err := e.eval(expr.Index, env)
	if err != nil {
		return nil, err
	}

	switch left := left.(type) {
	case *object.Hash:
		if !object.IsScalar(index) {
			return nil, errorAt(expr.Index, "%s cannot be a hash key", index.Type())
		}
		if value, ok := left.Get(index); ok {
			return value, nil
		}
		return object.Null{}, nil
	case *object.Array, object.String:
		i, ok := index.(object.Integer)
		if !ok {
			return nil, errorAt(expr.Index, "%s index must be an integer, not %s", left.Type(), index.Type())
		}
		if array, ok := left.(*object.Array); ok {
			if 0 <= i && i < object.Integer(len(array.Elements)) {
				return array.Elements[i], nil
			}
			return object.Null{}, nil
		}
		for _, r := range string(left.(object.String)) {
			if i == 0 {
				return object.String(r), nil
			}
			i--
		}
		return object.Null{}, nil
	}
	return nil, errorAt(expr, "%s cannot be indexed", left.Type())
}
