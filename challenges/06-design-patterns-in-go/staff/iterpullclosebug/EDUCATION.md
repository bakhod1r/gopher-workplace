# The Merge That Leaks a Goroutine per Request

## Intuition

`iter.Seq` is push: the producer drives, the consumer is a callback. Some
algorithms — merge, zip, diff, lookahead — need the opposite, because they must
hold the head of two sequences at once. `iter.Pull` inverts a sequence for you,
and it does it by *running the sequence on its own goroutine* that parks inside
`yield` and resumes when you call `next`.

That goroutine is a resource. It ends when the sequence returns on its own, or
when you call `stop`. There is no third way: it is not reachable from anywhere the
collector can see it as garbage, and a sequence like `Counter` never returns on
its own. So `stop` is as mandatory as `Close` on a file, and for two pulls you owe
two of them.

## Approach

1. Every `iter.Pull` gets its `stop`, and every `stop` gets a `defer` on the line
   after the pull that produced it.
2. `defer` because `Merge` has many exits: three `return`s inside the yield
   guards, a fall-through when both inputs run dry, and a panic unwinding from the
   consumer's loop body.
3. Calling `stop` on a sequence that already finished is a no-op, so there is no
   need to track which side ended — always defer both.

## Solution

```go
func Merge(a, b iter.Seq[int]) iter.Seq[int] {
	return func(yield func(int) bool) {
		nextA, stopA := iter.Pull(a)
		defer stopA()
		nextB, stopB := iter.Pull(b)
		defer stopB()

		// … unchanged merge loop …
	}
}
```

The buggy line is `nextB, _ := iter.Pull(b)`: it discards the stop function, which
compiles without a murmur because `_` is how Go says "I meant to drop this".

## Walkthrough

Follow one stopped merge of two endless counters.

`iter.Pull(a)` starts goroutine A; the first `nextA()` runs `Counter` until its
`yield(0)`, which parks A and hands `0` back. Same for B, parked at `yield(1)`.
`Merge` yields `0`; the consumer `break`s, so `yield` reports `false` and `Merge`
returns.

Fixed: the two defers run. `stopA` resumes goroutine A with a signal that makes
its `yield` report `false`, so `Counter` returns and A exits; `stopB` does the same
for B. Goroutine count back where it started.

Buggy: `stopA` runs, A exits — and B is still parked inside `yield(1)`, holding
`Counter`'s frame, waiting for a `next` that no longer exists anywhere in the
program. Nothing will ever wake it. 500 requests, 500 goroutines, measured 3 →
503.

The second test, `TestMergeStopsTheSecondSourceToo`, merges `Of()` with
`Counter(1, 2)`. The empty sequence returns immediately, so goroutine A exits on
its own no matter what `Merge` does — which localises the leak: the 500 goroutines
can only be the pull whose stop was dropped. A "fix" that adds a second
`defer stopA()` cannot pass it.

Note the shape of the test's `settle` helper: it polls `runtime.NumGoroutine` with
a deadline rather than sleeping a fixed time or blocking on a channel. A leak must
fail the test, never hang it.

## Pitfalls

- Dropping a `stop` with `_` — the bug. `go vet` has nothing to say about it.
- Calling `stop()` only on the success path, so the `return` inside the yield
  guard (the common case!) skips it.
- Assuming the goroutine is garbage-collected because nothing references `next`
  any more. A parked goroutine is a root, not garbage.
- Believing exhausted sequences make it moot: draining both inputs really does
  clean up, which is exactly why the bug survives every finite test.
- `defer stopA(); defer stopB()` written *before* the second pull exists — a
  compile error at best, a nil call at worst; defer each stop right after its own
  pull.
- Calling `stop` twice, or after the sequence finished, and adding a `sync.Once`
  to "protect" it: `stop` is already idempotent.
- Reaching for a `context` or a `time.AfterFunc` watchdog to reap the goroutine.
  The lifetime is lexical — a `defer` is the whole answer.
- Forgetting that a panic in the consumer's loop body unwinds through `Merge`;
  only a deferred `stop` survives that path.
