# The Allocation Rate That Went To The Moon

**Level:** senior  
**Topic:** 07-performance-engineering

## Context

The allocation-rate panel is flat at zero most of the time, and every few minutes it spikes to eighteen quintillion bytes per second. The spikes line up exactly with garbage collections: the live heap shrank, the subtraction was unsigned, and it wrapped.

## Task

Fix the single planted bug in [allocratewindowbug.go](allocratewindowbug.go):

1. Find and fix the one bug so the rate measures allocation, not the change in live heap.
2. A window containing a collection must report the real rate, not zero and not a wrapped value.
3. Out-of-order samples must still return 0.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  AllocRate({0, total 10000, heap 3000}, {2s, total 14000, heap 500})
Output: 2000
```

**Example 2:**

```
Input:  AllocRate({0, total 0, heap 0}, {1s, total 1000, heap 1000})
Output: 1000
```

**Example 3:**

```
Input:  PeakRate over four samples one second apart
Output: the busiest window's rate
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`TotalAlloc` is cumulative, `HeapAlloc` is live** | Only the cumulative counter can be differenced to get a rate. |
| 2 | **Unsigned subtraction wraps** | `uint64(500) - uint64(3000)` is a number near 1.8e19, not a negative one. |
| 3 | **Pick the metric that matches the question** | "How fast is it allocating" and "how big is the heap" are different series. |

## Hint

Which of the two counters can go down?

## Validate

```bash
make verify
```
