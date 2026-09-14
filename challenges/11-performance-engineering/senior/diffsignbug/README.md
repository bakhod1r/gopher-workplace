# The Diff That Celebrates Regressions

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

The optimisation shipped, the profile diff went green across the board, and production latency went up. The tool is reporting the change in the right magnitude and the wrong direction: it is measuring how much the *baseline* exceeds the candidate.

## Task

Fix the single planted bug in [diffsignbug.go](diffsignbug.go):

1. Find and fix the one bug so a candidate that costs less than the base produces a negative delta.
2. A candidate that costs more must produce a positive delta.
3. The union coverage, the dropping of unchanged rows and the ordering must all keep working.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Diff({a:10}, {a:4})
Output: [{a 10 4 -6}]
```

**Example 2:**

```
Input:  Diff({a:4}, {a:10})
Output: [{a 4 10 6}]
```

**Example 3:**

```
Input:  Diff({gone:7}, {new:9})
Output: [{new 0 9 9} {gone 7 0 -7}]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Sign conventions are load-bearing** | Everything downstream — colours, alerts, sorting — reads the sign. |
| 2 | **Magnitude ordering hides it** | Sorting by absolute value produces a sensible-looking report either way. |
| 3 | **State the convention** | "Negative is faster" belongs in the doc comment, not in the reader's head. |

## Hint

New minus old, or old minus new?

## Validate

```bash
make verify
```
