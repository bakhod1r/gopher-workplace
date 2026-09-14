# Cache Stampede

**Level:** staff
**Topic:** 05-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The routing table is expensive to build, is built on first use, and never changes afterwards. To keep the hot path free of lock contention someone added a fast path that checks the `ready` flag before taking the mutex. This is double-checked locking, it is the most-repeated concurrency bug in the industry, and it has been broken in every language that ever tried it without atomics.

The code in [cachestampede.go](cachestampede.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Lookup` so that:

1. `build` runs exactly once under a 128,000-lookup cold-start stampede — the graded constraint.
2. No lookup observes a partially published table.
3. `go test -race` reports no data race on the flag or on the map.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
(&RouteTable{}).Lookup("eu", build) => the weight build assigned to "eu"
```

**Example 2:**

```
table.Lookup("missing", build)      => 0
```

**Example 3:**

```
1000 concurrent Lookups             => build called exactly once
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Double-checked locking** | An unsynchronised read of a flag written under a lock is a data race, and the Go memory model gives it no meaning whatsoever. |
| 2 | **Publication is not a single store** | `t.table = build()` and `t.ready = true` are two stores; without an ordering edge a reader can see the flag before the map it announces. |
| 3 | **`-race` sees the read, not the symptom** | The detector reports the unsynchronised load immediately, without waiting for a corrupted lookup. |
| 4 | **Cheap correct options** | `sync.Once`, or reading the flag under the same mutex, or `atomic.Bool`/`atomic.Pointer` for a genuinely lock-free fast path. |

## Hint

Which happens-before edge orders the fast-path read of `ready` against the store performed under the lock? Write it down; if you cannot, there is not one.

## Validate

```bash
make verify
go test -race ./...
```
