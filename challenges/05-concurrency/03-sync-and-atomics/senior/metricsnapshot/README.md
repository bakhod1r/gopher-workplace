# Metric Snapshot

**Level:** senior
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Every request updates a gauge; the scrape endpoint reads all of them. Each series carries its own mutex so hot series do not contend with cold ones, and the scrape runs concurrently with live traffic — by design, because blocking requests for a metrics read is not acceptable.

The code in [metricsnapshot.go](metricsnapshot.go) compiles, takes a lock around every read, and still races. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Snapshot` so that:

1. Each gauge is read under **that gauge's own** lock — the one writers take.
2. Values come back in registration order.
3. An empty registry returns an empty non-nil slice.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
r := NewRegistry([]string{"a", "b"}); r.Add(0, 5); r.Snapshot()   => [5 0]
```

**Example 2:**

```
NewRegistry([]string{"a"}).Snapshot()   => [0]
```

**Example 3:**

```
NewRegistry(nil).Snapshot()   => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A mutex protects an address** | Copy the struct and you get a *different* mutex guarding *different* memory. |
| 2 | **`copy` hides the copy** | `go vet` catches `x := *p` but not a `copy()` of a slice of lock-bearing structs. |
| 3 | **Read under the writers' lock** | Locking something no writer will ever take is theatre; the read is still unsynchronised. |
| 4 | **Index, don't copy** | `&r.gauges[i]` keeps you on the original element. |

## Hint

Ask which mutex the writers in `Add` take, and whether `Snapshot` takes that same one.

## Validate

```bash
make verify
go test -race ./...
```
