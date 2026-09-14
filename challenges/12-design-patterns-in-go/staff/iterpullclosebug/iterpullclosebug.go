// Package iterpullclosebug — Gopher Workplace challenge.
package iterpullclosebug

import "iter"

// Of returns a finite sequence over the given values, in order.
//
// Examples:
//
//	Of(1, 2, 3)  // yields 1, 2, 3
func Of(values ...int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for _, v := range values {
			if !yield(v) {
				return
			}
		}
	}
}

// Counter returns an endless ascending sequence start, start+step, start+2*step,
// … It never finishes on its own: only a consumer that stops it ends it.
//
// Examples:
//
//	Counter(0, 2)  // yields 0, 2, 4, 6, …
func Counter(start, step int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for v := start; ; v += step {
			if !yield(v) {
				return
			}
		}
	}
}

// Merge returns the ascending merge of two ascending sequences.
//
// Merging needs to look at the head of both inputs at once, which a range loop
// cannot do, so Merge drives each input with iter.Pull. Each pull runs its
// sequence in a goroutine that is parked between values, and that goroutine
// lives until either the sequence finishes or the pull's stop function is
// called. Merge is used per request on sequences that never finish, so every
// path out of it — including a consumer that stops after one value — must leave
// no goroutine behind.
//
// Examples:
//
//	Merge(Of(1, 4), Of(2, 3))      // yields 1, 2, 3, 4
//	Merge(Counter(0, 2), Of())     // yields 0, 2, 4, …
//	Merge(Counter(0, 2), Counter(1, 2))  // yields 0, 1, 2, 3, …
func Merge(a, b iter.Seq[int]) iter.Seq[int] {
	return func(yield func(int) bool) {
		// CHANGE CODE BELOW THIS LINE
		nextA, stopA := iter.Pull(a)
		defer stopA()
		nextB, _ := iter.Pull(b)
		// CHANGE CODE ABOVE THIS LINE

		va, okA := nextA()
		vb, okB := nextB()
		for okA && okB {
			if va <= vb {
				if !yield(va) {
					return
				}
				va, okA = nextA()
			} else {
				if !yield(vb) {
					return
				}
				vb, okB = nextB()
			}
		}
		for okA {
			if !yield(va) {
				return
			}
			va, okA = nextA()
		}
		for okB {
			if !yield(vb) {
				return
			}
			vb, okB = nextB()
		}
	}
}
