# The Throughput Graph Reads A Billion Times Too Low

## Intuition

`float64(window)` converts the underlying `int64` nanosecond count. Dividing by it produces events per nanosecond. The function promises events per second.

## Approach

1. Divide by the window expressed in seconds.

## Solution

```go
return float64(events) / window.Seconds()
```

## Walkthrough

`PerSecond(300, 2*time.Second)` should be 150. The buggy version divides by 2000000000, giving 1.5e-7. Note that the error is a pure constant factor: relative comparisons between two panels still look sensible, and an alert threshold tuned against the broken numbers will keep firing correctly — which is exactly how a unit bug survives for months.

## Pitfalls

- `time.Duration(window / time.Second)` first, which truncates any sub-second window to zero.
- Mixing units across a codebase without saying so in the identifier; `windowNs` and `windowSec` cost nothing.
- Dividing by a window measured with a wall clock that can step; use `time.Since` on a monotonic reading.
