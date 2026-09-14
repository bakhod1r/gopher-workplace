# The Same Capture Names A Different p99 Symbol Every Time

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

Two runs of the analyser over the same capture disagree about which symbol owns the p99 row. The values match to the last bit; only the name changes. Hundreds of rows carry identical sample values, and which of them lands at the percentile index depends on the order the rows happened to arrive in — the ordering has no rule for breaking a tie, so the sort is free to place tied rows however it likes.

## Task

Fix the single planted bug in [percentiletiebreakbug.go](percentiletiebreakbug.go):

1. Find and fix the one bug so tied values are ordered by `Name` ascending and the answer depends only on the multiset of rows.
2. Ordering by `Value` ascending must not change, and the input slice must not be reordered.
3. Half a million rows must still be ranked in well under three seconds, with one working copy per query.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  PercentileRow([{b 2} {a 1} {c 3}], 0)
Output: {a 1}, true
```

**Example 2:**

```
Input:  PercentileRow([{z 5} {m 5} {d 5} {q 5} {g 5} {t 5} {a 1} {b 2} {c 9}], 50)
Output: {m 5}, true
```

**Example 3:**

```
Input:  PercentileRow(nil, 50)
Output: {}, false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Total order** | A comparator that returns 0 for distinct elements leaves their relative order unspecified. |
| 2 | **Sort stability** | `slices.SortFunc` is not stable; equal elements may end up anywhere among their block. |
| 3 | **Deterministic reporting** | A percentile over ties is only reproducible if the tie-break is part of the ordering. |

## Hint

What does the comparator return for two rows whose values are equal?

## Validate

```bash
make verify
```
