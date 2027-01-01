package object

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// Arrays share storage, but that must never show. This compares arrays that are
// made in random ways with plain copies.
func TestArraysNeverChange(t *testing.T) {
	for seed := range uint64(200) {
		r := rand.New(rand.NewPCG(seed, 0))
		arrays, want := []*Array{{}}, [][]Object{nil}
		for step := range 200 {
			i := r.IntN(len(arrays))
			if r.IntN(2) == 0 {
				i = len(arrays) - 1 // often continue with the latest one
			}
			a, copied := arrays[i], slices.Clone(want[i])
			if r.IntN(4) == 0 && len(copied) > 0 {
				a, copied = a.Rest(), copied[1:]
			} else {
				a, copied = a.Push(Integer(step)), append(copied, Integer(step))
			}
			arrays, want = append(arrays, a), append(want, copied)
		}
		for i := range arrays {
			if !slices.Equal(arrays[i].Elements, want[i]) {
				t.Fatalf("seed %d: array %d is %v, want %v", seed, i, arrays[i].Elements, want[i])
			}
		}
	}
}
