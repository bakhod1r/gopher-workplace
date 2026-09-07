# Token Refill

## Intuition

A token bucket refills *lazily*: nothing runs in the background, and each call computes how much has accrued since the last one. The formula is `elapsed × rate`, clamped at `capacity`.

The planted code asks only whether *any* time has passed and, if so, refills the bucket to full. Since every real request arrives at least a microsecond after the previous one, the bucket is full on essentially every call — the limiter allows an unbounded rate while looking, in code and in the burst test, exactly like a limiter.

The clamp is the other half. Without it, a bucket idle for an hour accrues 360_000 tokens and the tenant gets a burst nobody sized the backend for.

## Approach

1. Compute the elapsed seconds since `last`.
2. Add `elapsed × rate` tokens.
3. Clamp the total at `capacity`.

## Solution

```go
if elapsed := now.Sub(b.last).Seconds(); elapsed > 0 {
	b.tokens += elapsed * b.rate
	if b.tokens > b.capacity {
		b.tokens = b.capacity
	}
}
```

## Walkthrough

- `TestBurstIsCapacity` passes with the bug because the hand-driven clock does not move: the refill branch never runs.
- `TestRefillIsProportionalToTime` is the discriminator — 50ms at 100/s must buy exactly 5 requests, and the buggy version grants 10.
- `TestRefillCapsAtCapacity` forces the clamp: an hour of idleness must still only buy the burst.
- `TestSustainedRateOverAWindow` measures what an operator would measure — total requests over 500ms — with a tolerance that allows for the burst but not for an unlimited rate.
- `TestConcurrentCallersShareOneBucket` keeps the accounting exact under 200 simultaneous callers; the mutex around the whole read-modify-write is what makes that hold.
- The injected clock means none of these tests depend on wall-clock timing, so they are exact rather than flaky.

## Pitfalls

- Refilling to full whenever time has passed — the defect here.
- Integer tokens: with a 10ms interval and a 100/s rate, integer arithmetic truncates every partial token to zero and the bucket never refills.
- Forgetting to update `last`: elapsed time is then counted repeatedly, which is the same overshoot by another route.
- Refilling without the clamp: idle tenants accumulate an unbounded burst.
