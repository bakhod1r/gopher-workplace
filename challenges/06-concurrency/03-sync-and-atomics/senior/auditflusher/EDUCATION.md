# Audit Flusher

## Intuition

The branch nobody tests carefully is the one that does nothing. "Buffer is empty, return 0" reads as a trivial early exit — and it walks out of the function still holding the mutex. Every subsequent `Record`, `Flush` and `Buffered` blocks forever.

What makes this variant nasty is the traffic pattern. On a busy service the buffer is rarely empty, so the leak may not fire for hours; the first quiet minute at 3 a.m. wedges the process. The symptom (audit records stop) is a long way from the cause (an early return on an idle tick).

## Approach

1. List the exits: the empty-buffer `return 0` and the final `return n`.
2. Either unlock on both, or hoist a single `defer f.mu.Unlock()` after the `Lock`.
3. `defer` is the version that stays correct when someone adds a third exit next quarter.

## Solution

```go
func (f *Flusher) Flush() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.buf) == 0 {
		return 0
	}
	n := len(f.buf)
	f.buf = f.buf[:0]
	f.flushed += n
	f.batches++
	return n
}
```

## Walkthrough

- `TestFlusherUsableAfterEmptyTick` flushes an empty buffer first, then records in a goroutine with a three-second bound. With the bug, `Record` never returns and the test says so.
- The table test routes every call through `call`, which is why `empty_buffer` and `empty_then_empty` fail with a message instead of hanging the suite.
- `TestTickerAndTrafficTogether` interleaves 500 records with 500 ticks — mostly empty ones — and then asserts every record was eventually shipped.
- The `Batches` assertions pin the other half of the contract: an empty flush must not count as a batch, so a "fix" that falls through into the shipping path is caught.

## Pitfalls

- Unlocking on the buffered path only — the bug.
- Adding `defer f.mu.Unlock()` and keeping the manual unlock: a double unlock, and a fatal error rather than a hang.
- Reading `len(f.buf)` before locking "just to peek": a data race with `Record`, and stale by the time you act on it.
- Only ever testing flushes that ship something, which is how this class of bug survives review.
