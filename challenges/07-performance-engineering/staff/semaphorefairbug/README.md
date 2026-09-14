# The Permit Given Back Twice

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

Outbound enrichment calls run behind a concurrency limiter so the downstream
service sees at most four in flight. The limit held for months. After error
handling was added to the task path, the downstream team started reporting
bursts well over the agreed ceiling, growing through the day and resetting only
on deploy.

## Task

Fix the single planted bug in [semaphorefairbug.go](semaphorefairbug.go):

1. Make every `Do` release exactly the permits it acquired.
2. The error must still be returned to the caller unchanged.
3. Observed peak concurrency must never exceed the configured limit.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  l := NewLimiter(2); l.Do(func() error { return nil }); l.InFlight()
Output: 0
```

**Example 2:**

```
Input:  l := NewLimiter(2); three failing Do calls; l.InFlight()
Output: 0
```

**Example 3:**

```
Input:  NewLimiter(4).RunAll(400 tasks, one in three failing); Peak()
Output: at most 4
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Acquire/release must balance on every path** | The error path is a path, and it is the one that gets tested last. |
| 2 | **A permit leak is cumulative** | Each extra release permanently raises the effective limit for the rest of the process. |
| 3 | **Assert the peak, not the average** | An instrumented high-water mark makes an over-admission bug deterministic. |

## Hint

Count the acquires and the releases along the branch `Do` takes when `f` fails.

## Validate

```bash
make verify
```
