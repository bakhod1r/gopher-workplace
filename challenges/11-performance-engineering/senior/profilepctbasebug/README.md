# Every Profile Says The Top Rows Are 100% Of The Time

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

Whatever binary is profiled and however deep the tail, the top-5 table's percentages add up to exactly 100%. That would mean five functions account for the entire program every single time. The absolute values look fine; only the shares are wrong, and they are wrong in a way that makes the top rows look far hotter than they are.

## Task

Fix the single planted bug in [profilepctbasebug.go](profilepctbasebug.go):

1. Find and fix the one bug so each percentage is the entry's share of the whole profile.
2. Entries cut off by `n` must still count toward the base.
3. Ordering, formatting and the zero-total behaviour must not change.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Report([{a 1} {b 3}], 1)
Output: ["b 3 75.0%"]
```

**Example 2:**

```
Input:  Report([{a 5} {b 3} {c 2}], 2)
Output: ["a 5 50.0%" "b 3 30.0%"]
```

**Example 3:**

```
Input:  Report([{a 1} {b 1}], 5)
Output: ["a 1 50.0%" "b 1 50.0%"]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A percentage needs the right denominator** | The base is the population, not the sample you chose to display. |
| 2 | **Truncation is a display concern** | Cutting the table must not change the numbers already computed for it. |
| 3 | **Suspicious invariants** | Displayed shares summing to exactly 100% every time is evidence, not reassurance. |

## Hint

The base is accumulated after the slice has already been cut to `n`.

## Validate

```bash
make verify
```
