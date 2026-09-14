# Snapshot Pair

**Level:** staff
**Topic:** 05-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Two counters — requests served and requests failed — are published together on the status page and feed the error-rate alert. Individually each number is fine; what matters is that the *pair* describes one moment in the service's life. A snapshot showing more failures than requests produces an error rate above 100% and pages someone at three in the morning for a state that never existed.

The code in [snapshotpair.go](snapshotpair.go) compiles, is race-free, and returns the right numbers when nothing else is running. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Snapshot` so that:

1. The counters are still reported correctly for sequential use.
2. Every snapshot taken during heavy recording satisfies `failed <= served`.
3. The final totals are exact under 400_000 concurrent records.
4. `go test -race` stays clean.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
s.Record(true); s.Record(false); s.Snapshot()  => (2, 1)
```

**Example 2:**

```
fresh Stats                                     => (0, 0)
```

**Example 3:**

```
snapshots taken during a flood of failures      => never failed > served
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Atomicity spans values** | A consistent snapshot of *n* values requires one critical section, not *n*. |
| 2 | **Short locks are not free** | Releasing between reads admits a writer and destroys the relationship between them. |
| 3 | **Invariants across fields** | `failed <= served` is a property of the pair; nothing guards it if the pair is never held together. |
| 4 | **Race-free is not consistent** | Every read is properly locked here and the snapshot is still wrong. |

## Hint

The lock is dropped between the two reads. How many records can land in that gap, and which of the two numbers has seen them?

## Validate

```bash
make verify
go test -race ./...
```
