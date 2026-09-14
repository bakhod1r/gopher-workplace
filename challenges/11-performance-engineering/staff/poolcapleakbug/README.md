# The Pool Keeps Megabytes Of Payloads Nobody Can Reach

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

Resident memory grows in step with the pool's high-water mark and never comes down. Every pooled batch is empty by every measure the code exposes — length zero, ready for reuse — and yet the heap profile shows the payloads from the batches processed hours ago, still reachable. The slots past the batch's length are still holding references.

## Task

Fix the single planted bug in [poolcapleakbug.go](poolcapleakbug.go):

1. Find and fix the one bug so `Reset` releases every payload reference the batch held.
2. The row storage must still be reused — the capacity must not drop.
3. A reset batch must remain usable.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Add 4 payloads; Reset
Output: Len() == 0, Retained() == 0
```

**Example 2:**

```
Input:  Add 8 payloads; Reset
Output: cap unchanged
```

**Example 3:**

```
Input:  Get, Add 5, Put, Get
Output: Len() == 0, Retained() == 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Length hides, capacity retains** | `s[:0]` makes the elements invisible; the backing array still points at them. |
| 2 | **`clear` on a slice** | `clear(s)` zeroes the elements you can see — reset them before shrinking. |
| 3 | **Pooled objects live forever** | Anything a pooled object references is reachable for as long as the pool holds it. |

## Hint

`Retained` looks past the length. So does the garbage collector.

## Validate

```bash
make verify
```
