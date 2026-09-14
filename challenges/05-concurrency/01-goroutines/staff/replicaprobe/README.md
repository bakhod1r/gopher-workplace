# Replica Probe

**Level:** staff
**Topic:** 05-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The failover controller probes every replica at once and indexes the answer by replica position: `Lags(replicas, probe)[i]` is the lag of `replicas[i]`. Both the length and the order are contract. A short or shuffled result does not fail loudly — it fails as a controller that demotes a healthy replica because it read someone else's lag.

The code in [replicaprobe.go](replicaprobe.go) compiles and probes every replica concurrently. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Lags` so that:

1. The result has exactly one lag per replica.
2. Lag `i` belongs to replica `i`, whatever order the probes finish in.
3. 100_000 replicas probed at once lose nothing and shuffle nothing.
4. The function is race-free under `go test -race`.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Lags([]int{7, 8, 9}, identity)      => [7 8 9]
```

**Example 2:**

```
Lags([]int{40, 10, 30, 20}, identity) => [40 10 30 20]
```

**Example 3:**

```
Lags(nil, identity)                 => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`append` is read-modify-write** | Length, capacity and backing array are all mutated — never from two goroutines. |
| 2 | **Index writes are disjoint** | Distinct elements of one slice are distinct memory; concurrent writes need no lock. |
| 3 | **Preallocate for position** | `make([]T, n)` gives every goroutine a slot decided before it starts. |
| 4 | **Completion order ≠ input order** | Whichever probe returns first must not decide where its answer lands. |

## Hint

Two goroutines call `append` with the same length. What does the second one overwrite — and where did the first result go?

## Validate

```bash
make verify
go test -race ./...
```
