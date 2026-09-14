# The Second Comparison Against The Baseline Shows No Regressions

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The release gate captures a profile, diffs it against the stored baseline and fails the build on a regression. It works once. Every later capture in the same run comes back clean, no matter how much slower the binary got, and the stored baseline now holds numbers nobody recognises. Computing the diff consumed the thing it was comparing against.

## Task

Fix the single planted bug in [diffbaselinealiasbug.go](diffbaselinealiasbug.go):

1. Find and fix the one bug so `Diff` leaves both of its argument maps unchanged.
2. The returned diff must stay correct: `after[symbol] - base[symbol]` for every symbol in either map.
3. The returned map must be the caller's to write to — mutating it must not reach the baseline.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Diff({"a": 10}, {"a": 14})
Output: {"a": 4}, baseline still {"a": 10}
```

**Example 2:**

```
Input:  Diff({"a": 10, "b": 3}, {"a": 14, "c": 5})
Output: {"a": 4, "b": -3, "c": 5}
```

**Example 3:**

```
Input:  Diff({}, {})
Output: {}
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Maps are references** | Assigning a map copies a header; both names then address the same buckets. |
| 2 | **Input ownership** | A function handed a caller's collection may read it, not rewrite it, unless it says so. |
| 3 | **Sizing the result** | The diff needs its own map, and `make` with a size hint avoids rehashing on the way in. |

## Hint

Where does `delta` get its buckets from?

## Validate

```bash
make verify
```
