# Credit Flow

## Intuition

A buffered channel used as a semaphore enforces its ceiling through *blocking*. `l.slots <- struct{}{}` on a full channel parks the caller until somebody returns a credit; that pause is not a defect to be engineered away, it is the entire mechanism.

The planted code wraps the acquire in `select … default`, with a comment that sounds like good citizenship: don't make the caller wait, the queue would only move somewhere else. What it actually does is admit *every* caller once the credits run out. The limiter still counts, still returns credits, still passes a smoke test — and the ceiling is gone exactly when it matters, under burst.

The mirrored non-blocking release is the tell. A correct semaphore is symmetric: one acquire, one release. If the release needs a `default` arm to avoid blocking on an empty channel, that is because the acquire may not have taken anything.

## Approach

1. Make the acquire a plain blocking send — the caller waits for a credit.
2. Make the release a plain receive in a `defer`, so it runs even if `work` panics.
3. Delete both `default` arms.

## Solution

```go
l.slots <- struct{}{}
defer func() { <-l.slots }()

work()
```

## Walkthrough

- `TestDoRunsTheWork` passes with the bug: sequential callers never contend, so the `default` arm is never taken.
- The gauge counts entries into `work` and keeps the peak with a compare-and-swap loop, so the ceiling breach is measured rather than inferred.
- `TestCeilingHoldsUnderLoad` puts 2_000 callers against 4 credits — the burst that the `default` arm was supposedly protecting is the burst that breaks it.
- `TestSingleCreditSerialises` is the sharpest form: with one credit any overlap at all is a failure, and the buggy version overlaps dozens deep.
- `waitAll` bounds `Wait`, so a fix that loses credits (and stalls every later caller) is reported as a failure instead of hanging the suite.

## Pitfalls

- Non-blocking acquire — the defect here; it converts a limiter into a counter.
- Releasing without `defer`: a panicking `work` then leaks a credit permanently and shrinks the ceiling to zero over time.
- Releasing twice (a `defer` plus an explicit receive) — the opposite failure: the ceiling grows without bound, and a sequential caller deadlocks on the second receive.
- Sizing the channel from a config value read *after* `New`: the capacity is fixed at construction.
