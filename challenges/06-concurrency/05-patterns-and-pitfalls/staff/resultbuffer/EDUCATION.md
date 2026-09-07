# Result Buffer

## Intuition

`First` receives exactly one value and returns. The other seven probes then run to completion and try to send — on an unbuffered channel, with nobody left to receive. Each one parks forever, holding its stack, its result and whatever the probe captured.

Nothing fails. The answer is correct, the latency is right, and the process accumulates seven goroutines per request until it dies of it.

A buffered channel with one slot per sender removes the rendezvous entirely: every probe can deposit its answer and exit, whether or not anybody wants it. The unread values are garbage-collected along with the channel once `First` returns.

## Approach

1. Give the results channel a capacity of `shards`.
2. Nothing else changes: the winner is still whoever lands first.

## Solution

```go
// One slot per probe, so the losers can deposit their answer and exit.
results := make(chan result, shards)
```

## Walkthrough

- The correctness tests all pass with the bug — the answer was never wrong, only the resource behaviour.
- `TestAbandonedProbesFinish` counts probe completions with a `defer`, so it observes the losers finishing their *work*, and then settles the goroutine count to prove they also exited.
- `TestRequestsDoNotAccumulateGoroutines` is the resource ceiling: 2_000 requests of 8 probes, which turns seven parked goroutines per request into 14_000.
- Both settle helpers are bounded, so a leak is reported as a failure rather than a hang.
- Capacity `shards` is the exact size needed: every sender sends at most once, so no send can ever block.

## Pitfalls

- An unbuffered channel with more senders than receives — the defect here, and one of the most common goroutine leaks in Go.
- Buffering by one: it releases the second probe and parks the rest.
- Draining the remaining results before returning: it works, and it makes `First` as slow as the slowest shard, which defeats the design.
- Giving the probes a `select` with a done channel instead: correct, and more machinery than the one-word fix needs.
