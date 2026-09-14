# Stopping Early

## Intuition

`break` inside a `for … range seq` is compiled into `yield` returning `false`. That
boolean is the only channel the consumer has for saying "stop", and it has to travel
all the way back through every wrapper to the original producer. A stage that ignores
it keeps generating values nobody will read; a stage that swallows it turns a
`break` into a full drain.

`Limit` is that idea twice over. It stops the upstream when *it* has had enough, and
it relays the downstream's `false` when its own consumer has had enough.

## Approach

1. `Pairs` loops `i` from `0` to `len(s)-2`, yielding `(s[i], s[i+1])`, returning on
   a `false`.
2. `Limit` guards `n <= 0` before touching `seq` at all.
3. Inside, keep a counter in the closure. For each upstream pair: if the counter is
   spent, return `false` upstream; otherwise forward and return whatever the
   downstream `yield` returned.
4. `Count` ranges and increments.

## Solution

```go
func Pairs(s []int) iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		for i := 0; i+1 < len(s); i++ {
			if !yield(s[i], s[i+1]) {
				return
			}
		}
	}
}

func Limit(seq iter.Seq2[int, int], n int) iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		if n <= 0 {
			return
		}
		left := n
		for a, b := range seq {
			if !yield(a, b) {
				return
			}
			left--
			if left == 0 {
				return
			}
		}
	}
}

func Count(seq iter.Seq2[int, int]) int {
	n := 0
	for range seq {
		n++
	}
	return n
}
```

`return` from inside a `for … range seq` body is itself a `break`, so `range`
delivers `false` to `seq` for us — that is how both stops reach upstream.

## Walkthrough

`Limit(src, 2)` with a four-pair source: the range starts `src`, which produces
`(1,2)` and calls the wrapper's body. The body yields it downstream (`true`),
decrements `left` to 1, and continues. `src` produces `(3,4)`; it is yielded,
`left` hits 0, and the body `return`s. That return exits the `range` loop, which
makes the `yield` inside `src` report `false`, and `src` returns without producing
`(5,6)` — the test sees `produced == 2` and `finished == false`.

The early-`break` test is the same machinery driven from the other end: the consumer
breaks on the first pair, the wrapper's `yield` returns `false`, the wrapper returns,
and the `false` reaches `src` after exactly one produced pair.

## Pitfalls

- Collecting the upstream into a slice and slicing off the first `n`: correct output,
  but the source is fully drained — the whole point of the iterator is lost.
- Writing `for a, b := range seq { if left > 0 { yield(a, b); left-- } }`: the loop
  keeps pulling after the limit, and it ignores `yield`'s result.
- Checking `left == 0` *before* yielding but then `continue`ing instead of returning.
- Declaring `left := n` outside the returned closure, so a second `range` yields
  nothing.
- Starting `seq` before the `n <= 0` guard — a source with side effects then runs
  for a limit of zero.
- Off-by-one in `Pairs`: `i < len(s)` indexes `s[i+1]` out of range; `i+1 < len(s)`
  is the bound, and it also handles the empty and single-element cases for free.
