# The Fixed-Size Ring That Grows

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

Every request handler pushes its latency into a per-endpoint ring so the health endpoint can report a recent window without touching the metrics backend. The rings were sized once at startup and are supposed to be the one part of the service with a flat memory profile. Instead, resident memory tracks request count, and the reported window is a row of zeroes.

## Task

Fix the single planted bug in [latencyringcapbug.go](latencyringcapbug.go):

1. Find and fix the one bug so `Push` writes into the storage the ring already owns.
2. The ring's length and capacity must stay at the configured size no matter how many samples arrive.
3. `Snapshot` must return the newest `size` samples, oldest first, and `Newest` the last one pushed.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  r := NewRing(2); r.Push(1); r.Push(2); r.Snapshot()
Output: [1 2]
```

**Example 2:**

```
Input:  r := NewRing(2); r.Push(1); r.Push(2); r.Push(3); r.Snapshot(), r.Cap()
Output: [2 3], 2
```

**Example 3:**

```
Input:  r := NewRing(128); push 0, 2, 4, ..., 199998; r.Cap(), r.Newest()
Output: 128, 199998
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A ring writes, it does not append** | `make([]int64, n)` already has n usable slots; `append` adds an n+1st. |
| 2 | **Modular indexing** | The write position is the monotonic counter reduced modulo the size, which is what `Snapshot` and `Newest` already assume. |
| 3 | **`len` versus the logical window** | The slice is always full-length; how much of it is meaningful is tracked separately by the counter. |
| 4 | **Scale as the test** | The dial is 100000 pushes into a 128-slot ring: capacity must not move. |

## Hint

`make([]int64, n)` gives the ring n slots that are already there — look at what `Push` does with them.

## Validate

```bash
make verify
```
