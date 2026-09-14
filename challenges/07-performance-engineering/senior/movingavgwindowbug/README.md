# A Running Sum That Drifts

**Level:** senior  
**Topic:** 07-performance-engineering

## Context

The smoothed latency line starts out matching the raw data and slowly diverges from it, always upward. The window is the right width and the arithmetic is incremental — but each step is subtracting a sample that is still inside the window.

## Task

Fix the single planted bug in [movingavgwindowbug.go](movingavgwindowbug.go):

1. Find and fix the one bug so each step subtracts the sample that just left the window.
2. Every window's mean must equal the direct average of those `n` samples.
3. The guards and the window count must keep working.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Window([1 2 3 4], 2)
Output: [1.5 2.5 3.5]
```

**Example 2:**

```
Input:  Window([1 2 3 4 5], 3)
Output: [2 3 4]
```

**Example 3:**

```
Input:  Window([1 2 3 4], 4)
Output: [2.5]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **The window that leaves** | Entering `samples[i]`, leaving `samples[i-n]` — the element `n` positions back. |
| 2 | **Incremental sums accumulate errors** | One wrong index does not fail loudly; it drifts. |
| 3 | **Check against the direct computation** | The naive version is the oracle for the fast one. |

## Hint

When the window slides to include index `i`, which index falls out of it?

## Validate

```bash
make verify
```
