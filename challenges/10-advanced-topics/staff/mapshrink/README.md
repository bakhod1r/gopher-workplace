# The Map Gave Back Its Entries But Not Its Memory

**Level:** staff  
**Topic:** 10-advanced-topics

## Context

A burst loads two hundred thousand entries. They are deleted within the minute, `len` drops to ten, and the process keeps the burst's memory for the rest of the week. Go maps grow their bucket arrays and never shrink them: deleting an entry frees the entry, not the slot it lived in. The only way back is to build a fresh map — and the condition that is supposed to trigger that rebuild can never be true.

## Task

Fix the single planted bug in [mapshrink.go](mapshrink.go):

1. Find and fix the one bug so `Delete` rebuilds once the live entries fall below `peak/threshold`.
2. A map that is merely busy must not be rebuilt — rebuilding on every delete is worse than never shrinking.
3. The data must survive the rebuild, and deleted keys must stay deleted.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  1000 Sets, then 900 Deletes, threshold 4
Output: Rebuilds() >= 1, Peak() near Len()
```

**Example 2:**

```
Input:  100 Sets, then 10 Deletes, threshold 4
Output: Rebuilds() == 0
```

**Example 3:**

```
Input:  200000 Sets, then 199990 Deletes
Output: Len() 10, Peak() <= 40, Rebuilds() <= 20
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Maps do not shrink** | `delete` frees the entry; the bucket array stays at its high-water mark for the map's lifetime. |
| 2 | **Rebuild hysteresis** | A ratio, not a fixed count — and rebuilding costs O(live), so the threshold is what keeps it amortised. |
| 3 | **The high-water mark is the memory** | Track the peak, not the current length, to know what the map is actually costing. |

## Hint

Read the condition as arithmetic and ask which value of `len(s.m)` could satisfy it.

## Validate

```bash
make verify
```
