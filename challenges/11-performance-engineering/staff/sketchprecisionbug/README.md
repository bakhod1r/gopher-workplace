# The Merged Sketch Reports Fewer Samples Than One Shard Counted

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

Per-shard sketches are folded into a fleet total every minute. The total reports a hot symbol at roughly the count of a single shard, not the sum across shards, and the top-k table built from it ranks a symbol below one it dominates everywhere. A count-min sketch is allowed to overestimate; this one comes back under the true count, which is the one thing its contract rules out.

## Task

Fix the single planted bug in [sketchprecisionbug.go](sketchprecisionbug.go):

1. Find and fix the one bug so a merged sketch answers as though every observation counted by either sketch had been added to it directly.
2. The one-sided guarantee must hold after any number of merges: an estimate may be too high, never too low.
3. The sketch must stay fixed-size — `Cells()` must not change and `Add` must not allocate.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  a.Add("gc", 5); b.Add("gc", 5); a.Merge(b); a.Estimate("gc")
Output: at least 10
```

**Example 2:**

```
Input:  a.Add("read", 2); b.Add("write", 9); a.Merge(b)
Output: Estimate("read") >= 2, Estimate("write") >= 9
```

**Example 3:**

```
Input:  New(64).Merge(New(128))
Output: ErrWidth
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Count-min is one-sided** | Collisions can only add to a cell, so the row minimum is an upper bound, never a lower one. |
| 2 | **Linearity of the table** | The sketch of a union of two streams is the cell-wise sum of their sketches; that is why it merges at all. |
| 3 | **Bounded structures** | Fixed width and depth mean the error bound, not the memory, is what a merge can destroy. |

## Hint

Two shards each counting the same symbol five times: what does the cell hold afterwards?

## Validate

```bash
make verify
```
