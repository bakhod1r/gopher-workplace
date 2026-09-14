# Impression Counter

**Level:** staff
**Topic:** 05-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The ad server tallies billable impressions by splitting the batch across a handful of ingest workers. On a single-core box the totals matched the billing system exactly. On the 32-core production hosts the numbers come out slightly low, differently low on every run, and only under load.

The code in [impressioncounter.go](impressioncounter.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `TallyImpressions` so that:

1. Every impression is counted exactly once, for any number of workers.
2. The tally is exact for a 200,000-impression batch with 2, 8 and 32 workers — the graded constraint.
3. `go test -race` reports no data race.
4. The shared counter is touched **once per worker**, not once per impression: a contended atomic in the hot loop is a correctness fix that costs throughput.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
TallyImpressions([]string{"a", "bb"}, length, 2) => 3
```

**Example 2:**

```
TallyImpressions(nil, length, 4)                 => 0
```

**Example 3:**

```
TallyImpressions(events, length, 0)              => 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Go memory model** | Two goroutines touching the same variable with no happens-before edge, one of them writing, is a data race — the program has no defined behaviour, not merely a wrong number. |
| 2 | **`x += v` is not one operation** | It is load, add, store. Two workers can load the same value and one store then erases the other's work. |
| 3 | **`sync/atomic`** | `atomic.AddInt64` makes the read-modify-write indivisible and establishes the ordering the race detector is looking for. |
| 4 | **Contention and cache lines** | Every atomic add on one address bounces that cache line between cores; accumulating locally and adding once per worker keeps the parallelism worth having. |

## Hint

`wg.Wait()` gives you a happens-before edge at the *end*. What orders the workers against each other while they are still running?

## Validate

```bash
make verify
go test -race ./...
```
