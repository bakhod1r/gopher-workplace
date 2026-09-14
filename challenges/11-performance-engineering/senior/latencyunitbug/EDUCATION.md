# Every Latency Alert Silently Disabled

## Intuition

There are a thousand nanoseconds in a microsecond, a million in a millisecond, a billion in a second. Dividing by the wrong constant produces a number in a different unit that still looks like a plausible latency.

## Approach

1. Divide by 1e6.

## Solution

```go
return float64(ns) / 1_000_000
```

## Walkthrough

With the bug, a 250ms request reports 0.25 "ms" and passes a 100ms budget with room to spare. Ten seconds reports as 10, which is still under budget — the check can never fire, whatever happens in production.

## Pitfalls

- Naming a variable after the unit you meant rather than the one it holds.
- Comparing two values that went through the same wrong conversion, which cancels and hides the bug.
- Shipping a threshold check without one test that deliberately trips it.
