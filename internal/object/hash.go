package object

import (
	"maps"
	"slices"
)

// Hash maps scalar keys to values and remembers the order in which the keys
// were added.
//
// A hash never changes, but programs fill one by making a new hash for every
// entry. To avoid a copy each time, the new hash takes over the table of the old
// one, and the old one only remembers what was different. If the program uses the
// old one nevertheless, that gets a table of its own again.
type Hash struct {
	table *table // nil if another hash has taken it over

	// Without a table, this hash equals newer, except for the value of key.
	newer  *Hash
	key    Object
	value  Object
	hasKey bool // false if newer added the key
}

type table struct {
	keys   []Object // in the order in which they were added
	values map[Object]Object

	// takeovers counts how often a hash took this table over. It limits how many
	// steps a hash without a table can be away from one.
	takeovers int
}

func (t *table) clone() *table {
	return &table{keys: slices.Clone(t.keys), values: maps.Clone(t.values)}
}

// NewHash returns an empty hash.
func NewHash() *Hash { return &Hash{table: &table{values: map[Object]Object{}}} }

// Set returns a hash with the entries of h, in which key has the given value.
// The key must be a scalar.
func (h *Hash) Set(key, value Object) *Hash {
	t := h.ownTable()
	old, hasKey := t.values[key]
	set := &Hash{table: t}
	if t.takeovers > len(t.keys) {
		set.table = t.clone() // this costs no more than the takeovers before it
	} else {
		t.takeovers++
		*h = Hash{newer: set, key: key, value: old, hasKey: hasKey}
	}
	if !hasKey {
		set.table.keys = append(set.table.keys, key)
	}
	set.table.values[key] = value
	return set
}

// ownTable returns the table of h. If another hash has taken it over, h first
// gets a copy with the differences undone.
func (h *Hash) ownTable() *table {
	if h.table != nil {
		return h.table
	}
	var older []*Hash // from h to the last one without a table
	newest := h
	for ; newest.table == nil; newest = newest.newer {
		older = append(older, newest)
	}
	t := newest.table.clone()
	for _, o := range slices.Backward(older) {
		if o.hasKey {
			t.values[o.key] = o.value
		} else {
			delete(t.values, o.key)
			t.keys = t.keys[:len(t.keys)-1] // newer keys are at the end
		}
	}
	*h = Hash{table: t}
	return t
}

// Get returns the value for a scalar key.
func (h *Hash) Get(key Object) (Object, bool) {
	value, ok := h.ownTable().values[key]
	return value, ok
}

// Len returns the number of entries.
func (h *Hash) Len() int { return len(h.ownTable().keys) }

// Keys returns the keys in the order in which they were added. The caller must
// not modify the result. Nobody else does: a table only adds keys at the end.
func (h *Hash) Keys() []Object { return slices.Clip(h.ownTable().keys) }
