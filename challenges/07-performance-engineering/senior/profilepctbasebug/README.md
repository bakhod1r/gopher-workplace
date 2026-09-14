# Percentages That Sum To 400%

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

Every function in the top listing looks alarmingly hot: the leader is at 100%, the next at 60%, the one after at 55%. Adding the column up gives several hundred percent. Each row is being compared against the wrong denominator.

## Task

Fix the single planted bug in [profilepctbasebug.go](profilepctbasebug.go):

1. Find and fix the one bug so each row's share is its value over the profile total.
2. The shares of a complete profile must sum to 100.
3. Non-positive values must still be dropped, and the row ordering must not change.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Percentages({a:3 b:1})
Output: a at 75%, b at 25%
```

**Example 2:**

```
Input:  Percentages({a:50 b:30 c:20})
Output: shares summing to 100
```

**Example 3:**

```
Input:  Percentages({only:42})
Output: one row at 100%
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **The denominator is the total** | A share of the profile, not a share of the biggest entry. |
| 2 | **The single-row case hides it** | With one function both denominators agree, and so do all the tests you wrote first. |
| 3 | **A column summing past 100 is a bug** | For self time, the shares partition the samples exactly once. |

## Hint

Watch what the accumulator does with each value.

## Validate

```bash
make verify
```
