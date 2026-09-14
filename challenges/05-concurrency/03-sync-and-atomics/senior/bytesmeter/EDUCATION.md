# Bytes Meter

## Intuition

Rolling a counter is a read *and* a write to the same word, and the two must be indivisible. Split them and you get two bugs for the price of one.

First, the plain assignment `m.total = 0` is an ordinary store racing with every connection's `atomic.AddInt64` — a textbook data race, and `-race` says so. Second, even if the store were atomic, any addition landing between the load and the store is silently discarded: those bytes were never billed and are no longer in the window. Under a busy proxy that is real money.

`atomic.SwapInt64` is the single operation that means "take what is there and leave zero behind".

## Approach

1. Recognise the pattern: read-and-reset is a swap.
2. `n := atomic.SwapInt64(&m.total, 0)` returns the value that was there, atomically.
3. Bank `n` into the rolled total with another atomic add.
4. Every concurrent `Add` either lands before the swap (billed) or after it (in the new window).

## Solution

```go
func (m *Meter) Roll() int64 {
	n := atomic.SwapInt64(&m.total, 0)
	atomic.AddInt64(&m.rolled, n)
	return n
}
```

## Walkthrough

- The sequential table passes with the bug: with no concurrent adds, load-then-store is indistinguishable from a swap.
- `TestRollDuringTraffic` runs 16 connections against 200 rolls. `-race` reports the plain write in `Roll` racing with `AddInt64` in `Add`, and the run fails.
- The conservation assertion is the second net: `Rolled() + Total()` must equal every byte forwarded, and the message reports exactly how many went unbilled.
- After the fix both properties hold: no race, and 8000 bytes accounted for however the roll interleaves.

## Pitfalls

- `atomic.StoreInt64(&m.total, 0)` instead of a swap: race-free now, but the additions between the load and the store are still lost.
- Guarding `Roll` with a mutex while `Add` stays atomic — the two protocols do not synchronise with each other at all.
- Using `AddInt64(&m.total, -n)` after reading `n`: this actually preserves the concurrent adds and is a legitimate alternative, but it leaves the window slightly negative if the caller subtracts a stale figure. Swap says what you mean.
- Assuming a 64-bit aligned store "cannot be seen half-written" and therefore needs no atomic — the data race is about the memory model, not word tearing.
