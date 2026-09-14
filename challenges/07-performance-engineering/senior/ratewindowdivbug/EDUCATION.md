# A Throughput Graph Pinned At Zero

## Intuition

A rate is a count divided by a duration expressed in the unit you are reporting. Divide by nanoseconds and you have reported events per nanosecond.

## Approach

1. Convert the window to seconds before dividing.

## Solution

```go
return float64(CountIn(events, fromNS, widthNS)) / (float64(widthNS) / 1e9)
```

## Walkthrough

A thousand events in one second becomes `1000 / 1e9 = 0.000001` with the bug — small enough that a dashboard renders a flat line at zero, and consistent enough that nobody suspects the arithmetic.

## Pitfalls

- Mixing time units in one expression; keep nanoseconds internal and convert at the edge.
- Multiplying by 1e9 instead of dividing the denominator, which is the same fix written confusingly.
- Trusting a graph's shape as evidence its scale is right.
