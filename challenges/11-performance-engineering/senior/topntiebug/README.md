# A Report That Reorders Itself

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

Two engineers run the same analysis on the same profile and get top-ten lists in different orders. Diffing two reports produces noise. The values are identical; the tie-break is missing, and Go's randomised map iteration is leaking straight into the output.

## Task

Fix the single planted bug in [topntiebug.go](topntiebug.go):

1. Find and fix the one bug so equal values are ordered by name ascending.
2. The value ordering must stay descending.
3. Repeated calls on the same profile must produce identical output.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  TopN({a:3 b:9 c:1}, 2)
Output: [{b 9} {a 3}]
```

**Example 2:**

```
Input:  TopN({z:5 a:5 m:5}, 3)
Output: [{a 5} {m 5} {z 5}]
```

**Example 3:**

```
Input:  the same profile, 200 times
Output: the same rows every time
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Map order is deliberately randomised** | Anything built by ranging a map needs its own total order. |
| 2 | **`SortFunc` is not stable** | Equal elements may be reordered, so equal keys need a tie-break, not luck. |
| 3 | **Reproducibility is a feature** | A report you cannot diff against yesterday's is much less useful. |

## Hint

The comparison returns as soon as the values differ. What happens when they do not?

## Validate

```bash
make verify
```
