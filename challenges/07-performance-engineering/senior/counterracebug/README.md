# The Snapshot That Keeps Moving

**Level:** senior  
**Topic:** 07-performance-engineering

## Context

`Snapshot` takes the mutex, so the metrics exporter is safe — that was the reasoning. The exporter still reports numbers that change while it is serialising them, and once a week it dies with `concurrent map read and map write`. The lock protects the read of the pointer; nothing protects the map after the function returns.

## Task

Fix the single planted bug in [counterracebug.go](counterracebug.go):

1. Find and fix the one bug so a snapshot is unaffected by later writes.
2. Mutating the returned map must not change the counters.
3. Concurrent `Add` calls must still total exactly.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Add(hits,1); snap := Snapshot(); Add(hits,99); snap["hits"]
Output: 1
```

**Example 2:**

```
Input:  Add(a,1); snap := Snapshot(); Add(b,1); "b" in snap
Output: false
```

**Example 3:**

```
Input:  AddConcurrently(8, "hits", 5000)
Output: 40000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A map value is a reference** | Returning it hands out the shared state, whatever lock you took to do it. |
| 2 | **The lock ends at the return** | Everything the caller does with the result is outside the critical section. |
| 3 | **Copy inside the lock** | The copy is the snapshot; it is also what makes the returned value race-free. |

## Hint

What exactly is copied by `return c.m`?

## Validate

```bash
make verify
```
