# Ranging Over a Slice

## Intuition

An `iter.Seq[int]` is not data — it is a *recipe for a loop*. When you write
`for v := range seq`, the compiler turns the loop body into a function called
`yield` and hands it to `seq`. Your iterator's job is to call `yield` once per
element; the caller's `break` shows up as `yield` returning `false`.

Because the sequence is called anew by every `range`, all traversal state has to
live inside the returned closure. State kept outside it is consumed once and gone.

## Approach

1. `Values` returns `func(yield func(int) bool)` that loops over the captured slice.
2. Stop as soon as `yield` reports `false` — the caller left the loop.
3. `Indexed` is the same shape with a two-argument `yield`.
4. `Collect` ranges over the sequence, appending into a slice seeded non-nil.

## Solution

```go
func Values(s []int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for _, v := range s {
			if !yield(v) {
				return
			}
		}
	}
}

func Indexed(s []int) iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		for i, v := range s {
			if !yield(i, v) {
				return
			}
		}
	}
}

func Collect(seq iter.Seq[int]) []int {
	out := []int{}
	for v := range seq {
		out = append(out, v)
	}
	return out
}
```

## Walkthrough

`Collect(Values([]int{5, 4}))` first builds a closure over `[5 4]` — nothing is
traversed yet. `Collect` then ranges over it, which calls the closure with a `yield`
that appends. The closure loops: `yield(5)`, `yield(4)`, both return `true`, the loop
ends, the closure returns, and `range` finishes. `out` is `[5 4]`, a slice `Collect`
allocated itself — mutating the caller's original cannot reach it.

Ranging the same `seq` a second time calls the same closure again from the top, with
a fresh internal `i`, so it yields `5, 4` once more.

## Pitfalls

- Declaring `i := 0` *outside* the returned closure: the position survives the loop,
  so a second `range` yields nothing.
- Ignoring `yield`'s result. A `break` in the caller makes it return `false`, and
  calling `yield` again after that panics with "range function continued iteration
  after loop body exit".
- Writing `func Values(s []int) []int` and calling it an iterator — that is the copy
  the exercise is removing.
- Starting `Collect` with `var out []int`: it returns nil for an empty sequence.
- Returning the captured slice's backing array through some side channel, which
  re-leaks the internals the iterator was meant to hide.
- Assuming `Indexed` needs `Seq2[int, int]` keys to be unique — `Seq2` is just a pair,
  not a map.
