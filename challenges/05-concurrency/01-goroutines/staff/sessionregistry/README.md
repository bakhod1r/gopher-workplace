# Session Registry

**Level:** staff
**Topic:** 05-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The edge fleet keeps a per-session sighting count. Reads vastly outnumber writes, so the registry is guarded by an `RWMutex` — and someone, reasoning that "touching a session is mostly a read", took the read lock to do it. The counts come out low under load, and once in a while a pod dies with `fatal error: concurrent map writes`, which no `recover` can catch.

The code in [sessionregistry.go](sessionregistry.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Touch` so that:

1. Every sighting is counted: 32 workers × 4,096 touches over 16 sessions land exactly — the graded constraint.
2. `go test -race` reports no data race, and the run never throws `concurrent map writes`.
3. `Count` stays a read-lock operation: readers must still be able to run concurrently with each other.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
r.Touch("s1"); r.Count("s1")                => 1
```

**Example 2:**

```
r.Touch("s1"); r.Touch("s1"); r.Count("s1") => 2
```

**Example 3:**

```
r.Count("never-seen")                       => 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **What `RLock` promises** | Many readers may hold it at once. It excludes writers, and does nothing at all to exclude other readers from each other. |
| 2 | **`m[k]++` is a write** | It reads the bucket and stores back into it. Under a read lock, every concurrent holder does that to the same bucket. |
| 3 | **Maps have no tolerance for it** | The runtime's concurrent-write check throws a fatal error that unwinds nothing and cannot be recovered. |
| 4 | **No lock upgrade in Go** | `sync.RWMutex` cannot promote a read lock to a write lock; you must take `Lock` from the start. |

## Hint

Count how many goroutines can be inside `Touch` at the same instant, and what each of them is doing to the map.

## Validate

```bash
make verify
go test -race ./...
```
