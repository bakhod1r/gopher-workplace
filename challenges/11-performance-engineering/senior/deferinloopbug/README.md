# Held Until The Function Returns

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

The batch job takes one connection per item and gives it back when it is done — that was the design. Under a batch of ten items it works. Under a batch of a hundred thousand it exhausts the pool, because "when it is done" turned out to mean "when the whole batch is done".

## Task

Fix the single planted bug in [deferinloopbug.go](deferinloopbug.go):

1. Find and fix the one bug so at most one resource is open at any moment.
2. Every resource must still be released — the open count is zero when `ProcessAll` returns.
3. Each resource is closed exactly once; closing twice is an error.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  ProcessAll(t, 100); t.Peak()
Output: 1
```

**Example 2:**

```
Input:  ProcessAll(t, 10); t.OpenCount()
Output: 0
```

**Example 3:**

```
Input:  ProcessAll(t, 0); t.Peak()
Output: 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`defer` is function-scoped** | Not block-scoped, not loop-scoped; the loop just piles them up. |
| 2 | **Peak usage, not total usage** | The resource count is fine in aggregate and catastrophic at the high-water mark. |
| 3 | **Releasing at the end of an iteration** | Either call directly, or wrap the body in a closure so `defer` has a function to end. |

## Hint

Count how many `Close` calls are still pending when the loop is on its hundredth iteration.

## Validate

```bash
make verify
```
