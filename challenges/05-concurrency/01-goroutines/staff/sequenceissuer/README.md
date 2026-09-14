# Sequence Issuer

**Level:** staff
**Topic:** 05-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

Checkout hands every order a sequence number from a shared counter. The counter is touched only through `sync/atomic`, the race detector is silent, and the code has been in production for a year. The warehouse has spent that year occasionally shipping two parcels for one order — the duplicates are rare, they cluster under load, and nobody could reproduce them.

The code in [sequenceissuer.go](sequenceissuer.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `IssueOrderIDs` so that:

1. Every order gets a distinct id, and the ids form the gap-free sequence `1..orders`.
2. It holds for 200,000 orders issued by 2, 8 and 32 workers — the graded constraint.
3. The counter's final value equals the number of orders.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
IssueOrderIDs(3, 1) => [1 2 3], 3
```

**Example 2:**

```
IssueOrderIDs(0, 4) => [], 0
```

**Example 3:**

```
IssueOrderIDs(5, 0) => [], 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Atomic ≠ correct** | Each individual operation being atomic says nothing about a *sequence* of them. A load, an increment and a store is three operations with two windows in between. |
| 2 | **Read-modify-write primitives** | `atomic.AddInt64` is the whole operation in one indivisible step. That is the difference between it and `Load` + `Store`. |
| 3 | **Why `-race` stays silent** | The detector proves the absence of *unsynchronised* access; every access here is atomic, so there is nothing to report. The defect is logical, not a race. |
| 4 | **`CompareAndSwap` loops** | The general form when the new value depends on the old in a way `Add` cannot express: read, compute, swap only if unchanged, retry. |

## Hint

Two goroutines both execute the load. What does each of them then store?

## Validate

```bash
make verify
go test -race ./...
```
