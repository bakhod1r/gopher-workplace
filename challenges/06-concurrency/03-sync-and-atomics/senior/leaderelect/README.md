# Leader Election

**Level:** senior
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Every scheduler replica races to claim the lease at the start of a term, and exactly one may win — two leaders means every cron job fires twice. The claim is a single atomic word, deliberately, because this runs on the hot path of every replica's control loop.

The code in [leaderelect.go](leaderelect.go) compiles, is completely free of data races, and elects two leaders. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Acquire` so that:

1. Exactly one caller per term is told it won, however many race.
2. A caller that loses returns false without changing anything.
3. `Release` frees the lease so the next term can be claimed.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
e.Acquire("node-a")   => true
```

**Example 2:**

```
e.Acquire("node-a"); e.Acquire("node-b")   => true, then false
```

**Example 3:**

```
32 replicas race   => exactly 1 true
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Check-then-act** | Two atomic operations are not one atomic operation; the gap between them is the bug. |
| 2 | **`CompareAndSwap`** | Tests and sets in a single instruction, and reports whether *you* were the one who changed it. |
| 3 | **CAS as an election** | The hardware picks exactly one winner among N racers — no lock, no coordinator. |
| 4 | **Race-free ≠ correct** | Every access here is atomic, so `-race` is silent; the invariant is still violated. |

## Hint

Between the `Load` and the `Store`, how many other replicas can run?

## Validate

```bash
make verify
go test -race ./...
```
