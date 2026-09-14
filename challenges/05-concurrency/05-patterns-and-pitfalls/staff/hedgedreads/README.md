# The Losers of a Hedged Read

**Level:** staff
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The read path hedges: it asks every replica at once and takes the first answer, keeping tail latency off the slowest node. The pattern is textbook and the answers are correct. Under production traffic the process accumulates goroutines at two per request until it is scheduling more stacks than work.

The code in [hedgedreads.go](hedgedreads.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `HedgedRead` so that:

1. The first answer to arrive is returned.
2. Every losing replica goroutine can finish and exit once the winner is chosen.
3. An empty replica set returns `ErrNoReplicas` without starting anything.
4. Twenty thousand hedged reads leave the goroutine count where they found it.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  HedgedRead([r0, r1, r2], "k")
Output: one of "r0:k", "r1:k", "r2:k", nil
```

**Example 2:**

```
Input:  HedgedRead(nil, "k")
Output: "", ErrNoReplicas
```

**Example 3:**

```
Input:  20_000 hedged reads over 3 replicas
Output: goroutine count back at the baseline
```

_Explanation:_ two losers per read must not accumulate.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Unbuffered send blocks** | A send with no receiver parks its goroutine forever — the leak has no error and no log line. |
| 2 | **Sizing the result channel** | Capacity `len(replicas)` guarantees every participant can deposit its answer and leave. |
| 3 | **Leaks are a load problem** | One read looks perfect; the pattern only fails at the request rate it exists for. |

## Hint

Exactly one value is ever received from this channel. Count how many are sent, and ask what the other senders are doing afterwards.

## Validate

```bash
make verify
go test -race ./...
```
