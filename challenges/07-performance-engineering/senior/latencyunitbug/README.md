# Every Latency Alert Silently Disabled

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

The 100ms budget check has never fired, not once, not even during the incident where requests took ten seconds. The comparison is right and the budget is right. The conversion turns nanoseconds into seconds and calls them milliseconds, so every duration is reported a thousand times too small.

## Task

Fix the single planted bug in [latencyunitbug.go](latencyunitbug.go):

1. Find and fix the one bug so nanoseconds convert to milliseconds.
2. `Format` must render 1,500,000ns as `"1.50ms"`.
3. `OverBudget` must flag a 250ms request against a 100ms budget, and the inclusive limit must keep working.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Millis(1500000)
Output: 1.5
```

**Example 2:**

```
Input:  Format(250000000)
Output: "250.00ms"
```

**Example 3:**

```
Input:  OverBudget(250000000, 100)
Output: true
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **1e6 nanoseconds per millisecond** | 1e9 is the conversion to seconds, and the two are easy to swap. |
| 2 | **A unit bug disables a threshold** | Everything stays below a limit that is effectively a thousand times larger. |
| 3 | **An alert that never fires is not proof of health** | Test the alert with a value that must trip it. |

## Hint

Count the zeros in the divisor.

## Validate

```bash
make verify
```
