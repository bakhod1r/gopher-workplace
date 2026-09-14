# The Render Path Copies The Whole Profile To Read One Row

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

A panel that shows the single hottest symbol allocates a copy of the entire entry set on every render. The scan that follows is already correct and already linear — it just walks a copy nobody asked for, so a panel refresh allocates megabytes and gives the GC a large short-lived object every second.

## Task

Fix the single planted bug in [allocceilingbug.go](allocceilingbug.go):

1. Find and fix the one bug so `Hottest` scans the caller's slice directly and allocates nothing.
2. Ties must still go to the name that sorts first.
3. The input must not be modified or reordered.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Hottest([{a 1} {b 3} {c 2}])
Output: {b 3}, true
```

**Example 2:**

```
Input:  Hottest([{zeta 5} {alpha 5}])
Output: {alpha 5}, true
```

**Example 3:**

```
Input:  Hottest(nil)
Output: {}, false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Copy only to protect a mutation** | A read-only scan needs no defensive copy; nothing it does can disturb the caller. |
| 2 | **Large short-lived allocations** | They do not leak, they just make the GC run more often — visible as allocation rate, not as heap size. |
| 3 | **Allocation budgets** | `AllocsPerRun == 0` turns "this is a read path" into something the tests enforce. |

## Hint

Ask what the copy protects against, given that the loop only reads.

## Validate

```bash
make verify
```
