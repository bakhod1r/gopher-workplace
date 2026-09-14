# The Top-10 Table That Changes Between Runs

**Level:** senior  
**Topic:** 07-performance-engineering

## Context

Two engineers profile the same binary, run the same report, and paste different top-10 tables into the ticket. The values match exactly. Only the rows that tie are in a different order — and at the cut-off line, a tie decides which symbol appears at all.

## Task

Fix the single planted bug in [topntiebug.go](topntiebug.go):

1. Find and fix the one bug so rows with equal values are ordered by name, A to Z.
2. Ordering by value, hottest first, must not change.
3. The input slice must not be reordered.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  TopN([{a 1} {b 3} {c 2}], 2)
Output: [{b 3} {c 2}]
```

**Example 2:**

```
Input:  TopN([{zeta 5} {alpha 5}], 2)
Output: [{alpha 5} {zeta 5}]
```

**Example 3:**

```
Input:  TopN([{zeta 5} {alpha 5} {mid 5}], 1)
Output: [{alpha 5}]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Comparator argument order** | `cmp.Compare(a, b)` ascends, `cmp.Compare(b, a)` descends — the swap is invisible at a glance. |
| 2 | **Tie breaks are part of the contract** | A report others compare across runs needs a total order, not just a value order. |
| 3 | **Truncation amplifies ties** | At the `n`th row, the tie break decides inclusion, not just position. |

## Hint

The value comparison and the name comparison do not read in the same direction.

## Validate

```bash
make verify
```
