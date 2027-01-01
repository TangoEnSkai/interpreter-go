package object

import (
	"maps"
	"math/rand/v2"
	"slices"
	"testing"
)

// Hashes take tables over from each other, but that must never show. This
// compares hashes that are made and read in random ways with plain copies.
func TestHashesNeverChange(t *testing.T) {
	type plain struct {
		keys   []Object
		values map[Object]Object
	}
	for seed := range uint64(300) {
		r := rand.New(rand.NewPCG(seed, 0))
		keyCount := 1 + r.IntN(30)
		hashes, want := []*Hash{NewHash()}, []plain{{values: map[Object]Object{}}}
		check := func(i int) {
			t.Helper()
			h, w := hashes[i], want[i]
			if h.Len() != len(w.keys) || !slices.Equal(h.Keys(), w.keys) {
				t.Fatalf("seed %d: hash %d has the keys %v, want %v", seed, i, h.Keys(), w.keys)
			}
			for key := range Integer(keyCount) {
				value, ok := h.Get(key)
				if wanted, wantOK := w.values[key]; value != wanted || ok != wantOK {
					t.Fatalf("seed %d: hash %d has %v, %v for the key %d, want %v, %v", seed, i, value, ok, key, wanted, wantOK)
				}
			}
		}
		for step := range 200 {
			i := len(hashes) - 1 // mostly continue with the latest one
			if r.IntN(4) == 0 {
				i = r.IntN(len(hashes))
			}
			key, value := Integer(r.IntN(keyCount)), Integer(step)
			w := plain{slices.Clone(want[i].keys), maps.Clone(want[i].values)}
			if _, ok := w.values[key]; !ok {
				w.keys = append(w.keys, key)
			}
			w.values[key] = value
			hashes, want = append(hashes, hashes[i].Set(key, value)), append(want, w)
			if r.IntN(8) == 0 {
				check(r.IntN(len(hashes)))
			}
		}
		for _, i := range r.Perm(len(hashes)) {
			check(i)
		}
	}
}

// However many changes lie between two hashes, going back is limited by the
// number of entries.
func TestOldHashesAreCheapToRead(t *testing.T) {
	first := NewHash().Set(Integer(0), Integer(0))
	h := first
	for i := range Integer(100_000) {
		h = h.Set(Integer(0), i)
	}
	steps := 0
	for o := first; o.table == nil; o = o.newer {
		steps++
	}
	if steps > 3 {
		t.Errorf("the first hash is %d steps away from a table", steps)
	}
	if v, _ := first.Get(Integer(0)); v != Integer(0) {
		t.Errorf("the first hash has the value %v, want 0", v)
	}
}
