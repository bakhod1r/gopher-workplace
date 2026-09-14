# The Diff That Blames The Wrong Function

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

The nightly benchmark diff has been green for a month while p99 climbed. Every regression it does report turns out to be a function that got *faster*, and the one that doubled is filed under "improvements".

## Task

Fix the single planted bug in [diffsignbug.go](diffsignbug.go):

1. Find and fix the one bug so a cost increase reads positive.
2. A function missing from either profile still gets a delta.
3. Unchanged functions read exactly zero.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  DiffFlat({a:10}, {a:30})
Output: a: +20
```

**Example 2:**

```
Input:  DiffFlat({a:30}, {a:10})
Output: a: -20
```

**Example 3:**

```
Input:  DiffFlat({gone:7}, {new:5})
Output: gone: -7, new: +5
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Diff direction is a contract** | "after minus before" is the only order in which a bigger number means slower. |
| 2 | **Sign errors survive tests** | Every magnitude assertion passes; only a signed comparison catches it. |
| 3 | **Downstream filters inherit the bug** | `Regressions` is correct code producing the exact opposite report. |

## Hint

The magnitudes are all right. Read one of them out loud as a sentence: "this function changed by minus twenty" — did it get faster or slower?

## Validate

```bash
make verify
```
