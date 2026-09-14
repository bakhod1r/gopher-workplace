# The Span That Ends Before It Starts

## Intuition

`EndNS - StartNS` is a duration only when the span is well formed. When it is not, the expression is a negative number, and adding it removes real measured time from the total.

## Approach

1. Skip spans that fail the validity check.

## Solution

```go
if Valid(s) {
	total += s.EndNS - s.StartNS
}
```

## Walkthrough

For `[{a,0,10}, {b,30,20}]` the correct total is 10: span `a` contributes 10 and span `b` is unusable. The planted version adds `20-30 = -10` and reports 0, which looks like "no work happened" rather than "one span was corrupt". Guarding on `Valid` keeps the total honest, and `DroppedCount` reports separately how much of the trace was thrown away.

## Pitfalls

- Clamping with `max(0, end-start)` instead of skipping: it removes the negative but pretends a corrupt span was a zero-length one, so the dropped count and the total disagree.
- Taking the absolute value, which invents a duration out of a broken timestamp pair.
- Rejecting zero-length spans as malformed; an instantaneous event is legitimate.
