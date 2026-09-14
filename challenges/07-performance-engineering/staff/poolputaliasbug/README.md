# The Buffer That Went Back Too Early

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The record encoder was moved onto a shared free list of byte buffers to stop
the allocator showing up at the top of every profile. Throughput improved and
the allocation rate collapsed as expected. Then the ingest team started seeing
records in the output stream that carried another record's id, and only ever
under load.

## Task

Fix the single planted bug in [poolputaliasbug.go](poolputaliasbug.go):

1. Make the record `Render` returns independent of the pooled buffer.
2. The buffer must still go back to the pool before `Render` returns.
3. Records rendered concurrently must all stay distinct and correct.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  p := NewPool(1, 64); Render(p, 7, []int{1, 2})
Output: "7:1,2"
```

**Example 2:**

```
Input:  p := NewPool(1, 64); a := Render(p, 111, []int{9}); Render(p, 222, []int{8}); string(a)
Output: "111:9"
```

**Example 3:**

```
Input:  RenderAll(NewPool(1, 64), []int{1, 2, 3, 4})
Output: ["1:", "2:", "3:", "4:"]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A slice is a view, not a value** | Returning a slice returns a pointer into someone else's memory. |
| 2 | **Pooling transfers ownership** | Once `Put` runs, the buffer belongs to the next caller, and the caller may be on another goroutine. |
| 3 | **Copy at the boundary** | The moment a pooled buffer's contents cross out of the function is the moment they must be copied. |

## Hint

Look at what `out` points at after `Put` has handed that memory to someone else.

## Validate

```bash
make verify
```
