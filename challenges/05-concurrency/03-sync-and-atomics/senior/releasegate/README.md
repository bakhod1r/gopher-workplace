# Release Gate

**Level:** senior
**Topic:** 05-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Deploy workers park at a release barrier until the rollout controller opens it. The gate is one-shot and sticky: once released it stays released, so workers that arrive late walk straight through. Releasing is a fleet-wide event — every pod waiting at the barrier is supposed to go at once.

The code in [releasegate.go](releasegate.go) compiles, and a rollout with a single worker works perfectly. Release a fleet of eight and seven of them never come back. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Release` so that:

1. Every worker parked in `Wait` proceeds when the gate is released.
2. Workers arriving after the release do not block at all.
3. `Passed()` ends equal to the number of workers.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
g.Release(); g.Wait()   => returns immediately
```

**Example 2:**

```
8 workers park; g.Release()   => all 8 proceed, Passed() == 8
```

**Example 3:**

```
g.Released()   => true after Release
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`Signal` vs `Broadcast`** | `Signal` wakes *one* waiter; `Broadcast` wakes all of them. |
| 2 | **State change scope** | Ask how many waiters the new state satisfies — one resource, or a sticky flag for everyone. |
| 3 | **Sticky conditions** | `released` never goes back to false, so every waiter's predicate is now true; waking one is a lost wake-up for the rest. |
| 4 | **Bounded waits in tests** | The failure is asserted with a deadline and a count, not by hanging. |

## Hint

Count how many parked workers the state change made eligible, then count how many the wake-up call actually wakes.

## Validate

```bash
make verify
go test -race ./...
```
