// Package object defines the values that a Gopher program works with.
package object

import (
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/TangoEnSkai/interpreter-go/internal/ast"
	"github.com/TangoEnSkai/interpreter-go/internal/token"
)

// Type names the type of a value, as shown in error messages.
type Type string

// The types of values.
const (
	NullType     Type = "null"
	IntegerType  Type = "integer"
	BooleanType  Type = "boolean"
	StringType   Type = "string"
	ArrayType    Type = "array"
	HashType     Type = "hash"
	FunctionType Type = "function"
)

// Object is a value. All values are immutable.
type Object interface {
	Type() Type
}

// Scalar values. Two of them are equal exactly if they are equal as Go
// interface values, which also makes them usable as map keys.
type (
	// Null is the absence of a value.
	Null struct{}
	// Integer is a 64-bit signed integer.
	Integer int64
	// Boolean is true or false.
	Boolean bool
	// String is a sequence of characters.
	String string
)

// Compound values.
type (
	// Array is a list of values. Its elements must not be modified. Push and
	// Rest make new arrays that share them.
	Array struct {
		Elements []Object

		// free is the number of unused places at the end of the storage that
		// holds the elements. All arrays in the same storage share the counter.
		// It is nil if the storage has no room, or is not known to have any.
		free *int
	}

	// Function is a function defined in the program, together with the
	// environment it was defined in.
	Function struct {
		Literal *ast.FunctionLiteral
		Env     *Environment
	}

	// Builtin is a function provided by the interpreter. Fn writes program
	// output, if any, to out.
	Builtin struct {
		Name string
		Fn   func(out io.Writer, args []Object) (Object, error)
	}
)

// Type implements Object.
func (Null) Type() Type { return NullType }

// Type implements Object.
func (Integer) Type() Type { return IntegerType }

// Type implements Object.
func (Boolean) Type() Type { return BooleanType }

// Type implements Object.
func (String) Type() Type { return StringType }

// Type implements Object.
func (*Array) Type() Type { return ArrayType }

// Type implements Object.
func (*Hash) Type() Type { return HashType }

// Type implements Object.
func (*Function) Type() Type { return FunctionType }

// Type implements Object.
func (*Builtin) Type() Type { return FunctionType }

// IsScalar reports whether o can be compared with == and used as a hash key.
func IsScalar(o Object) bool {
	switch o.(type) {
	case Null, Integer, Boolean, String:
		return true
	}
	return false
}

// Truthy reports whether o counts as true in a condition. Only false and null
// do not.
func Truthy(o Object) bool { return o != Boolean(false) && o != Null{} }

// Push returns an array with the elements of a, followed by x.
//
// If a reaches up to the free places of its storage, x goes there. Otherwise
// another array has already used them, and the elements are copied to a new
// storage with some room. Adding many elements one by one therefore takes linear
// time and memory, even while the program still holds all the shorter arrays.
func (a *Array) Push(x Object) *Array {
	n := len(a.Elements)
	if a.free != nil && *a.free > 0 && *a.free == cap(a.Elements)-n {
		*a.free--
		return &Array{Elements: append(a.Elements, x), free: a.free}
	}
	elements := append(slices.Clip(a.Elements), x) // append copies, because there is no capacity left
	free := cap(elements) - len(elements)
	return &Array{Elements: elements, free: &free}
}

// Rest returns an array without the first element of a, which must not be empty.
func (a *Array) Rest() *Array { return &Array{Elements: a.Elements[1:], free: a.free} }

// Hash maps scalar keys to values and remembers the order in which the keys
// were added.
type Hash struct {
	keys   []Object
	values map[Object]Object
}

// NewHash returns an empty hash.
func NewHash() *Hash { return &Hash{values: map[Object]Object{}} }

// Set adds an entry. It is meant for building a hash; do not call it once the
// hash is visible to the program. The key must be a scalar.
func (h *Hash) Set(key, value Object) {
	if _, ok := h.values[key]; !ok {
		h.keys = append(h.keys, key)
	}
	h.values[key] = value
}

// Get returns the value for a scalar key.
func (h *Hash) Get(key Object) (Object, bool) {
	v, ok := h.values[key]
	return v, ok
}

// Keys returns the keys in insertion order. The caller must not modify the
// result.
func (h *Hash) Keys() []Object { return h.keys[:len(h.keys):len(h.keys)] }

// Limits on what Inspect shows. Values can share parts, so the text of a value
// may be exponentially larger than the value itself.
const (
	maxInspectDepth = 100
	maxInspectLen   = 1 << 24
)

// Inspect returns o as it would be written in a program. In very large values,
// it replaces some parts by "...".
func Inspect(o Object) string {
	var b strings.Builder
	inspect(&b, o, 0)
	return b.String()
}

func inspect(b *strings.Builder, o Object, depth int) {
	if depth > maxInspectDepth || b.Len() > maxInspectLen {
		b.WriteString("...")
		return
	}
	switch o := o.(type) {
	case Null:
		b.WriteString("null")
	case Integer:
		b.WriteString(strconv.FormatInt(int64(o), 10))
	case Boolean:
		b.WriteString(strconv.FormatBool(bool(o)))
	case String:
		b.WriteString(token.Quote(string(o)))
	case *Array:
		b.WriteByte('[')
		for i, elem := range o.Elements {
			if i > 0 {
				b.WriteString(", ")
			}
			inspect(b, elem, depth+1)
		}
		b.WriteByte(']')
	case *Hash:
		b.WriteByte('{')
		for i, key := range o.keys {
			if i > 0 {
				b.WriteString(", ")
			}
			inspect(b, key, depth+1)
			b.WriteString(": ")
			inspect(b, o.values[key], depth+1)
		}
		b.WriteByte('}')
	case *Function:
		b.WriteString(o.Literal.String())
	case *Builtin:
		b.WriteString("builtin " + o.Name)
	}
}

// Display returns o as text for output: strings appear without quotes, and
// everything else as in Inspect.
func Display(o Object) string {
	if s, ok := o.(String); ok {
		return string(s)
	}
	return Inspect(o)
}
