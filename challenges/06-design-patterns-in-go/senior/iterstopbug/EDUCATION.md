# The Iterator That Will Not Stop

## Intuition

`iter.Seq[V]` is `func(yield func(V) bool)`. That `bool` is the entire back-channel
from consumer to producer: `true` means "keep going", `false` means "the loop body no
longer exists". The compiler rewrites `for e := range seq` into a `yield` closure
holding the loop body, and any exit from that body — `break`, `return`, a `panic`
unwinding through it — makes the next `yield` call report `false`.

`yield(e)` with the result discarded is legal Go, so nothing fails at compile time.
It fails at run time, on the *second* call after the stop, with "range function
continued iteration after loop body exit" — the runtime's guard against a loop body
running after its function has returned.

## Approach

1. Check what `yield` returns.
2. Return from the iterator when it is `false`, before doing any more work.

## Solution

```go
func (l *Log) Entries() iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, e := range l.entries {
			l.reads++
			if !yield(e) {
				return
			}
		}
	}
}
```

## Walkthrough

`FirstWithPrefix("err:")` ranges over `Entries`. Entries 1 and 2 do not match, so the
loop body ends normally and `yield` returns `true`. Entry 3 matches, the body
`return`s from `FirstWithPrefix` — which is an exit from the loop — so that `yield`
call returns `false`.

Fixed, the iterator returns there: three entries read, `l.reads == 3`, and the
`return` in `FirstWithPrefix` completes. Buggy, the iterator ignores the `false`,
increments `reads` to 4 and calls `yield` again — and the runtime panics, because the
frame that `yield` would return into is gone.

`TestYieldFalseStopsTheIteration` shows the same defect without the panic: it passes
its own `yield` that always returns `false` and counts the calls. A correct iterator
calls it once; the buggy one calls it five times, and because this `yield` is a plain
function rather than a compiled loop body, there is no runtime guard to trip — just a
count that proves the protocol was ignored.

## Pitfalls

- Discarding `yield`'s result — the whole bug, and it compiles silently.
- `if yield(e) { return }` — the inverted condition: it stops after the first
  *successful* yield.
- Setting a `stopped` flag but only checking it at the top of the *next* outer loop,
  so one extra `yield` still happens.
- `break` instead of `return` when there is cleanup below the loop that assumes a
  live consumer.
- Doing the per-element work (here `l.reads++`, in real code a read or an RPC) after
  deciding to continue rather than before the `yield` that may be refused.
- Assuming `recover` makes it survivable: the panic is the runtime protecting itself,
  and swallowing it leaves the consumer's loop half-executed.
- Forgetting that `return` and `goto` out of a range body are stops too — it is not
  only `break`.
