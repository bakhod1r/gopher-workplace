# Contention Disappeared The Day Sampling Was Turned Down

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

Mutex profiling was sampling every event in staging and was turned down to one in a hundred before it went to production. The contention report came back almost empty: the stacks everyone knows are hot show a handful of nanoseconds, and the rarely contended ones vanished entirely. The captures are fine — the runtime reported exactly what it was asked to. What the report does with the sampling rate is the problem.

## Task

Fix the single planted bug in [mutexprofratebug.go](mutexprofratebug.go):

1. Find and fix the one bug so the returned records estimate the events that happened, not the ones that were reported.
2. Rate 1 must return the capture unchanged, and the input slice must not be modified.
3. Scaling stays one pass with a single allocation for the result.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Scale([{a 3 700}], 1)
Output: [{a 3 700}]
```

**Example 2:**

```
Input:  Scale([{a 3 700}], 100)
Output: [{a 300 70000}]
```

**Example 3:**

```
Input:  Scale([{rare 1 1000}], 1000)
Output: [{rare 1000 1000000}]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`SetMutexProfileFraction`** | The argument is a divisor on what is recorded: one event in `rate` is reported. |
| 2 | **Estimating from a sample** | To get back to the population you undo the sampling, which means multiplying by the fraction's denominator. |
| 3 | **Integer division discards** | Scaling the wrong way does not merely shrink the numbers; small counts become zero and the stack leaves the report. |

## Hint

Rate 1 is the only rate where both directions agree.

## Validate

```bash
make verify
```
