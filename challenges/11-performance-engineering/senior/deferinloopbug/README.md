# Handles Pile Up Until The Loop Finishes

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

A batch job opens one resource per item and is supposed to hold exactly one at a time. In production it exhausts the file descriptor limit partway through a large batch, and the failure only appears for batches above a few thousand items. Nothing leaks permanently — after the function returns, everything is released. It is the peak that is wrong, and the peak grows with the batch size.

## Task

Fix the single planted bug in [deferinloopbug.go](deferinloopbug.go):

1. Find and fix the one bug so at most one resource is held at a time, whatever the batch size.
2. Items skipped by the `continue` must release theirs too.
3. Everything must still be released by the time `ProcessAll` returns, and the return value must not change.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  ProcessAll(t, ["a" "b" "c"])
Output: 3, Peak 1, Live 0
```

**Example 2:**

```
Input:  ProcessAll(t, ["" "a" ""])
Output: 1, Peak 1, Live 0
```

**Example 3:**

```
Input:  ProcessAll(t, 1000 items)
Output: 1000, Peak 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`defer` is function-scoped** | It runs when the function returns, not when the loop iteration ends. |
| 2 | **Peak vs leak** | Every resource is eventually freed, so this never shows as a leak — only as exhaustion under load. |
| 3 | **Releasing past a `continue`** | The fix must cover the early-skip path too, or it trades one bug for another. |

## Hint

Count how many `Close` calls are pending when the tenth iteration begins.

## Validate

```bash
make verify
```
