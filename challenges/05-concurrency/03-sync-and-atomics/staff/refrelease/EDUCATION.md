# Ref Release

## Intuition

`Add` already tells you the answer. Its return value is the counter *as of your own decrement* — a fact that belongs to your goroutine and nobody else's. Throwing it away and calling `Load` afterwards asks a different question: "what is the count now?", which any other goroutine may have changed in between.

With the last two holders releasing together, the interleaving `Add(-1)`, `Add(-1)`, `Load`, `Load` is entirely ordinary — and both loads return 0. Both holders conclude they were last, and the buffer goes back to the pool twice. Over 20_000 rounds the test observes it as a handful of extra recycles; in production it is one request reading another's bytes, hours later, with no stack trace pointing here.

The correct protocol is a single indivisible step: whoever's `Add` *returns* zero is by definition the unique last holder.

## Approach

1. Capture the value `Add(-1)` returns.
2. Recycle if and only if that value is 0.
3. Never re-read the counter to make the decision.

## Solution

```go
if b.refs.Add(-1) == 0 {
	b.recycle()
}
```

## Walkthrough

- The sequential cases pass with the bug: releases that never overlap always give the last one a clean zero.
- `TestConcurrentFinalReleasesRecycleOnce` starts the last two holders behind a `start` channel so they release together, and repeats 20_000 times — a rare interleaving becomes a certainty.
- The failure message names the consequence (a buffer in the pool under two owners) rather than the mechanics, because that is what the on-call engineer will actually be looking at.
- `TestDeepSharingRecyclesExactlyOnce` widens it to 16 simultaneous holders and additionally pins `Refs()` at 0, so a fix that skips the recycle entirely also fails.
- Everything here is race-free under `-race` both before and after the fix: this is a logic defect built on correct atomics.

## Pitfalls

- Splitting an atomic decrement from the test of its result — the defect here.
- Guarding the recycle with `if b.Refs() <= 0`: same race, now also recycling on a negative count.
- Using a mutex around the counter but still re-reading it after unlocking: identical gap.
- Recycling on `Add(-1) < 0`: never fires for the true last holder and fires for every over-release afterwards.
