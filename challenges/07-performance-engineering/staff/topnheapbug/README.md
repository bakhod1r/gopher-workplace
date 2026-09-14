# The Top-N That Keeps Everything

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The slow-query reporter keeps the hundred worst queries out of a stream that runs into the millions per hour. It reports the right hundred, and it has been reporting them since it shipped. What it also does is grow: the reporter's heap profile tracks the request count for the whole scrape interval, and the per-sample cost climbs steadily through the interval instead of staying flat.

## Task

Fix the single planted bug in [topnheapbug.go](topnheapbug.go):

1. Make the selector trim its retained slice back to n after an insert.
2. `Top` must keep returning the same values, largest first, including when fewer than n values have been offered.
3. Over a hundred thousand pushes the retained storage must stay at n and the shift count must stay linear in the stream length.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  NewTopN(3).PushAll([]int{1, 2, 3, 4}).Top()
Output: [4 3 2]
```

**Example 2:**

```
Input:  NewTopN(4), push 1..8, Len()
Output: 4
```

**Example 3:**

```
Input:  NewTopN(100), push 0..99999 in order, Len()
Output: 100
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Bounded selection** | Top-N is O(n) state and O(n) work per item; retaining the stream makes it O(stream) of both. |
| 2 | **Reslicing to trim** | `s[:k]` is how a slice gives length back; `s[:len(s)]` gives nothing back. |
| 3 | **Counting work, not timing it** | An instrumented shift counter proves the quadratic behaviour deterministically, where a stopwatch would only hint at it. |

## Hint

The guard around the trim is right; read what the trim itself resizes to.

## Validate

```bash
make verify
```
