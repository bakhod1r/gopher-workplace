# Exported Histograms Keep Changing After They Were Taken

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The exporter takes a snapshot of the latency histogram, hands it to the encoder, and by the time the payload is written the numbers no longer match the ones that were read. Two exports taken a minute apart come back identical, both showing the counts as of the moment the encoder ran. The snapshot is not a snapshot: it is a second view of the table the collector is still writing into.

## Task

Fix the single planted bug in [copyonwritealiasbug.go](copyonwritealiasbug.go):

1. Find and fix the one bug so a snapshot is independent of the histogram it came from, in both directions.
2. `Snapshot` must stay one table copy — no per-bucket allocation.
3. `New`, `Observe`, `Bucket` and `Len` keep their current behaviour.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  h := New(2); h.Observe(0, 1); s := h.Snapshot(); h.Observe(0, 1)
Output: s.Bucket(0) == 1, h.Bucket(0) == 2
```

**Example 2:**

```
Input:  h := New(3); h.Observe(2, 5); s := h.Snapshot(); s.Observe(2, 100)
Output: h.Bucket(2) == 5
```

**Example 3:**

```
Input:  New(0).Snapshot()
Output: Len() == 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A slice is a header** | Copying a slice value copies pointer, length and capacity — never the elements. |
| 2 | **Full slice expressions** | `s[:n:n]` caps the capacity so appends reallocate; it does not detach existing elements. |
| 3 | **Copy-on-write** | The copy has to happen somewhere; if no `make` plus `copy` runs, both sides share one array. |

## Hint

Which of the two histograms owns the array after `Snapshot` returns?

## Validate

```bash
make verify
```
