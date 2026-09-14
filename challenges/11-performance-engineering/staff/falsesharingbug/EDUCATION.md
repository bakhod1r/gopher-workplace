# The Counters That All Pointed At One Cell

## Intuition

The whole design rests on one property: worker `w` is the only goroutine that ever touches `cells[w]`. That property is what makes a plain `+=` legal here. Writing to `cells[0]` from every worker breaks it twice over — the sharding is gone, so the increments race and get lost, and the padding that was supposed to keep the workers off each other's cache lines now guarantees they all sit on one.

## Approach

1. Index the cell by the worker id the caller passed in.
2. Nothing else changes: the plain `+=` is correct once each worker owns its slot.
3. Confirm with `-race`, which reports the shared-slot version and stays silent on the fixed one.

## Solution

```go
c.cells[worker].n += delta
```

## Walkthrough

`TestEachWorkerOwnsItsCell` is the deterministic one: a single `c.Add(2, 7)` on fresh counters should give `PerWorker() == [0 0 7 0]`, and the buggy code gives `[7 0 0 0]` with no concurrency involved at all.

The scale test shows the cost. Eight goroutines each run 200000 increments against `cells[0].n`. Each increment is load, add, store; when two workers load the same value and both store back, one increment vanishes. In practice the total comes back a few hundred thousand short of 1600000 and differs on every run — a lost-update count, not a rounding error. The fixed version reports exactly 1600000 and each `PerWorker` entry is exactly 200000.

## Pitfalls

- Wrapping the shared `cells[0]` increment in an atomic: it makes the total exact and `-race` clean, but every worker still hammers one cache line, and `PerWorker` still reports all the traffic against worker 0.
- Adding a mutex around `Add`: correct, and it serialises the hot path the sharded design exists to avoid.
- Removing the padding because "it isn't doing anything": the padding is what keeps the *fixed* version fast; the eight cells would otherwise share a line and ping-pong it between cores.
