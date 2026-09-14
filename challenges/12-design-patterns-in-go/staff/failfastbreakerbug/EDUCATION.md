# The Breaker That Never Trips

## The bug

The failure path computes the new count into a local and never stores it:

```go
failures := b.failures + 1
if failures >= b.threshold {
	b.state = Open
	b.openedAt = b.now()
}
return err
```

`b.failures` stays 0 forever. Every failure computes `0 + 1`, compares 1 against
the threshold, and throws the result away. For any threshold above 1 the
condition is never true, so the breaker never opens and every request reaches the
upstream.

## Why it looks correct

The shape is right: increment, compare, trip. Reading it quickly, `failures` and
`b.failures` are the same word, and the comparison uses the correct `>=` against
the correct threshold. Nothing is missing at the level of *logic* — only the
assignment that makes the logic persist.

The unit tests that usually accompany a breaker pass, too, if they are written
with a threshold of 1: `0 + 1 >= 1` trips, so the state machine appears to work
end to end. Half-open, cooldown, reset-on-success — all fine, because they are
driven by `b.state`, which *is* written.

And the two most visible signals agree with each other and are both wrong:
`Failures()` reports 0 and `State()` reports closed, which reads as "the upstream
is fine" rather than "the counter is broken".

## The fix

Store it:

```go
b.failures++
if b.failures >= b.threshold {
	b.state = Open
	b.openedAt = b.now()
}
return err
```

Now the run accumulates across calls, `Failures()` reports it, and the threshold
comparison means something. The success path already resets `b.failures = 0` and
closes the breaker, which is what makes the count *consecutive* rather than
cumulative.

## Walkthrough

`TestSustainedFailureStopsReachingTheUpstream` is the dial. Ten thousand requests
against a failing upstream must produce exactly `threshold` calls: five. The buggy
version produces ten thousand — which is precisely the incident, an outage
amplified by the component installed to contain it.

`TestProbesAreRationedByTheCooldown` covers the other half of the guarantee. Once
open, the breaker allows one probe per cooldown window; the test advances a fake
clock through four windows and expects `threshold + 4` upstream calls. Rationing
matters as much as opening: a breaker that reopened on every request after the
cooldown would still hammer the upstream.

`TestThresholdOfOne` is the trap. With `threshold == 1` the buggy code trips
correctly — `0 + 1 >= 1` — so a test suite written only around that value is green
while production, configured with 5, never opens. It is worth keeping the test
*and* knowing it cannot catch this.

`TestSuccessResetsTheRun` pins the accounting: two failures then a success then a
failure must not trip a threshold-3 breaker, because the run restarted.

## Pitfalls

- Counting cumulative failures instead of consecutive ones: the breaker eventually
  trips on a healthy upstream that has had a bad hour spread over a week.
- Tripping with `>` instead of `>=`, so it opens one failure late — a rounding
  error in the contract, invisible until someone counts.
- Setting `b.state = Open` without `b.openedAt`: the cooldown then measures from
  the zero time and the breaker is instantly half-open.
- Counting the failure *before* calling `fn`, so a call in flight is charged twice
  under concurrency.
- Holding the lock across `fn()`: correct accounting, and now one slow upstream
  serialises every caller.
- Trusting `State()` in tests. It reflects the breaker's opinion of itself; the
  number that matters is how many calls reached the upstream.
