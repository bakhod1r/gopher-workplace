# Token Bucket

**Level:** staff
**Topic:** 06-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The gateway admits requests against a hard API quota bought from an upstream vendor: exactly `capacity` calls per window, and every call over the line is billed at the punitive rate. The bucket is implemented with atomics, `-race` is clean, and the monthly invoice keeps showing a few hundred calls more than the quota — always during the traffic peak.

The code in [tokenbucket.go](tokenbucket.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `GrantTokens` so that:

1. The bucket grants exactly `capacity` tokens when demand exceeds it, and exactly the demand otherwise.
2. It holds for 200,000 requests against capacities of 1, 100 and 10,000, with 2, 8 and 32 workers — the graded constraint.
3. No token is granted after the budget reaches zero.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
GrantTokens(10, 3, 2) => 3
```

**Example 2:**

```
GrantTokens(2, 10, 4) => 2
```

**Example 3:**

```
GrantTokens(10, 0, 4) => 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Check-then-act** | A test and the action it guards must be one indivisible step, or every racer passes the same test before any of them acts. |
| 2 | **`CompareAndSwap` loops** | Read the current value, compute the next, swap only if nothing changed, retry otherwise. This is the general shape when `Add` alone cannot express the rule. |
| 3 | **Why `-race` is silent** | Every access is atomic, so there is no unsynchronised memory to report. The defect is in the composition, not in the accesses. |
| 4 | **Overshoot is unbounded in the worker count** | With 32 workers, up to 32 of them can pass the same `remaining > 0` check on the last token. |

## Hint

Between your check of `remaining` and your decrement of it, how many other goroutines can run?

## Validate

```bash
make verify
go test -race ./...
```
