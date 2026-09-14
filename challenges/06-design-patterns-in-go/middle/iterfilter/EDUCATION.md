# A Lazy Pipeline

## Intuition

A slice-returning `Filter` has to finish before its caller can start. A
sequence-returning `Filter` has nothing to finish: it returns a closure that, when
finally ranged, pulls one value from upstream, decides, and hands it down. The whole
chain runs one element at a time, driven from the *bottom* by the consumer.

That inversion is what makes `First` over a 1000-element source touch two elements.
It also means each stage must return the moment its downstream says stop — the
`return` inside a `for … range seq` body is what tells the upstream to stop as well.

## Approach

1. Every stage returns `func(yield func(int) bool)` and does its work inside.
2. `Of` ranges the variadic slice; `Filter` skips non-matching values; `Map` yields
   `f(v)`.
3. In all three, `if !yield(x) { return }`.
4. `First` ranges the sequence, records the value, and returns immediately — the
   implicit `break` stops the pipeline.

## Solution

```go
func Of(values ...int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for _, v := range values {
			if !yield(v) {
				return
			}
		}
	}
}

func Filter(seq iter.Seq[int], keep func(int) bool) iter.Seq[int] {
	return func(yield func(int) bool) {
		for v := range seq {
			if !keep(v) {
				continue
			}
			if !yield(v) {
				return
			}
		}
	}
}

func Map(seq iter.Seq[int], f func(int) int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for v := range seq {
			if !yield(f(v)) {
				return
			}
		}
	}
}

func First(seq iter.Seq[int]) (int, bool) {
	for v := range seq {
		return v, true
	}
	return 0, false
}
```

## Walkthrough

`First(Map(Filter(counted(1000), even), double))`. Building the chain calls three
constructors, each returning a closure — the source has produced nothing.

`First` ranges the `Map` closure, which ranges the `Filter` closure, which ranges the
source. The source produces `1`; `Filter`'s `keep` rejects it and `continue`s. The
source produces `2`; `Filter` yields it to `Map`, which yields `4` to `First`.
`First` immediately `return`s from the loop body — a `break` — so `Map`'s `yield`
reports `false`, `Map` returns, `Filter`'s `yield` reports `false`, `Filter` returns,
and the source's `yield` reports `false` and it returns too. Two values produced,
one `f` call, 998 elements never touched.

## Pitfalls

- Collecting inside a stage (`out := []int{}; for v := range seq {…}; return
  Of(out...)`) — the output is right, laziness is gone, and the source is drained.
- Doing work in the constructor rather than in the returned closure; the
  "building reads nothing" test catches exactly this.
- `Filter` calling `yield` for rejected values with a sentinel, instead of skipping.
- Swallowing `yield`'s `false` and `continue`ing: the next `yield` call panics with
  "range function continued iteration after loop body exit".
- Calling `f` for values that are filtered out afterwards — order the stages so the
  cheap predicate runs first, and never pre-apply `f`.
- Hoisting per-run state (a counter, a `seen` map, a `sync.Once`) outside the
  returned closure, which makes the second `range` behave differently from the first.
