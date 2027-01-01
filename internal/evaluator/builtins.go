package evaluator

import (
	"fmt"
	"io"
	"unicode/utf8"

	"github.com/TangoEnSkai/interpreter-go/internal/object"
)

// builtins are the functions that every program can use. A program may define
// other values under the same names.
var builtins = map[string]*object.Builtin{}

// IsBuiltin reports whether name is that of a built-in function.
func IsBuiltin(name string) bool { return builtins[name] != nil }

func init() {
	register("len", 1, func(args []object.Object) (object.Object, error) {
		switch arg := args[0].(type) {
		case object.String:
			return object.Integer(utf8.RuneCountInString(string(arg))), nil
		case *object.Array:
			return object.Integer(len(arg.Elements)), nil
		case *object.Hash:
			return object.Integer(arg.Len()), nil
		}
		return nil, unexpected(args[0], "a string, an array or a hash")
	})
	registerArray("first", 1, func(array *object.Array, _ []object.Object) object.Object {
		if len(array.Elements) == 0 {
			return object.Null{}
		}
		return array.Elements[0]
	})
	registerArray("last", 1, func(array *object.Array, _ []object.Object) object.Object {
		if len(array.Elements) == 0 {
			return object.Null{}
		}
		return array.Elements[len(array.Elements)-1]
	})
	registerArray("rest", 1, func(array *object.Array, _ []object.Object) object.Object {
		if len(array.Elements) == 0 {
			return object.Null{}
		}
		return array.Rest()
	})
	registerArray("push", 2, func(array *object.Array, args []object.Object) object.Object {
		return array.Push(args[1])
	})
	register("keys", 1, func(args []object.Object) (object.Object, error) {
		hash, ok := args[0].(*object.Hash)
		if !ok {
			return nil, unexpected(args[0], "a hash")
		}
		return &object.Array{Elements: hash.Keys()}, nil
	})
	register("set", 3, func(args []object.Object) (object.Object, error) {
		hash, ok := args[0].(*object.Hash)
		if !ok {
			return nil, unexpected(args[0], "a hash")
		}
		if !object.IsScalar(args[1]) {
			return nil, fmt.Errorf("%s cannot be a hash key", args[1].Type())
		}
		return hash.Set(args[1], args[2]), nil
	})
	register("str", 1, func(args []object.Object) (object.Object, error) {
		s := object.Display(args[0])
		if len(s) > maxStringLen {
			return nil, fmt.Errorf("string is too long")
		}
		return object.String(s), nil
	})
	builtins["puts"] = &object.Builtin{Name: "puts", Fn: puts}
}

// puts prints its arguments, each on a line of its own.
func puts(out io.Writer, args []object.Object) (object.Object, error) {
	for _, arg := range args {
		if _, err := fmt.Fprintln(out, object.Display(arg)); err != nil {
			return nil, err
		}
	}
	return object.Null{}, nil
}

// register adds a built-in function that takes the given number of arguments.
func register(name string, params int, fn func(args []object.Object) (object.Object, error)) {
	builtins[name] = &object.Builtin{Name: name, Fn: func(_ io.Writer, args []object.Object) (object.Object, error) {
		if len(args) != params {
			return nil, fmt.Errorf("wrong number of arguments: want %d, got %d", params, len(args))
		}
		return fn(args)
	}}
}

// registerArray adds a built-in function whose first argument is an array.
func registerArray(name string, params int, fn func(array *object.Array, args []object.Object) object.Object) {
	register(name, params, func(args []object.Object) (object.Object, error) {
		array, ok := args[0].(*object.Array)
		if !ok {
			return nil, unexpected(args[0], "an array")
		}
		return fn(array, args), nil
	})
}

func unexpected(arg object.Object, want string) error {
	return fmt.Errorf("argument must be %s, not %s", want, arg.Type())
}
