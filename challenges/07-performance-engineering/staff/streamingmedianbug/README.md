# The Streaming Median That Drifts

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The latency dashboard computes a rolling median from the request stream with the classic two-heap estimator, because sorting a hundred thousand samples per scrape was the single most expensive thing the metrics endpoint did. The new estimator is fast and, on the four-sample smoke test, right. In production it reads a whole sample low, and the further the traffic skews upward the worse it gets.

## Task

Fix the single planted bug in [streamingmedianbug.go](streamingmedianbug.go):

1. Restore the invariant that the two halves never differ by more than one element.
2. `Value` must match a sorted reference exactly, for odd and even counts.
3. The estimator must stay correct over a hundred thousand samples, including a strictly ascending stream.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  push 1, 2, 3
Output: 2
```

**Example 2:**

```
Input:  push 4, 1, 3, 2
Output: 2.5
```

**Example 3:**

```
Input:  push 1..100000 in order
Output: 50000.5
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **The two-heap median** | A max-heap of the lower half and a min-heap of the upper half; the median sits at one or both tops. |
| 2 | **The size invariant** | `Value` is only the middle if the halves differ by at most one; anything looser reads off-centre. |
| 3 | **Rebalancing is symmetric** | Whatever you allow one side to exceed the other by, you must allow the other side too. |

## Hint

Compare the slack the lower half is given with the slack the upper half is given.

## Validate

```bash
make verify
```
