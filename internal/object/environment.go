package object

// Environment holds the names defined in a scope.
type Environment struct {
	names map[string]Object // allocated on first use
	outer *Environment
}

// NewEnvironment returns an empty scope inside outer, which is nil for the
// outermost scope.
func NewEnvironment(outer *Environment) *Environment {
	return &Environment{outer: outer}
}

// Get looks a name up in this scope and the ones around it.
func (e *Environment) Get(name string) (Object, bool) {
	for ; e != nil; e = e.outer {
		if value, ok := e.names[name]; ok {
			return value, true
		}
	}
	return nil, false
}

// Set defines a name in this scope, replacing an earlier definition in it.
func (e *Environment) Set(name string, value Object) {
	if e.names == nil {
		e.names = map[string]Object{}
	}
	e.names[name] = value
}
