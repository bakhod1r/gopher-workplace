# The Default That Never Lands

## Intuition

The branch is correct and the default exists — but `_ = DefaultRetry` evaluates the
variable and throws it away. `c.strategy` is still nil, so the panic happens later,
inside `Waits`, at a line that looks blameless.

`_ =` exists to silence "declared and not used" and similar compiler complaints. It
is exactly the shape a half-finished edit leaves behind, and the compiler will never
object again.

## Approach

1. Store the default instead of evaluating it.
2. Do it in the constructor, so every method can assume a non-nil strategy.

## Solution

```go
func NewClient(strategy Retry, maxTries int) *Client {
	c := &Client{strategy: strategy, maxTries: maxTries}
	if c.strategy == nil {
		c.strategy = DefaultRetry
	}
	return c
}
```

## Walkthrough

`NewClient(nil, 3)` builds a client whose `strategy` field stays nil under the bug.
`Waits` then calls `c.strategy(attempt)` — calling a nil func value is a nil pointer
dereference, and the stack points at `Waits`, not at the constructor that accepted
the nil.

With the assignment in place, the nil never leaves `NewClient`, and every method
downstream is free of nil checks.

## Pitfalls

- Guarding at every call site (`if c.strategy != nil`) instead of fixing
  construction: three methods today, and the fourth one forgets.
- Defaulting inside `Waits` but not `TotalWait` — or the reverse.
- Comparing with `DefaultRetry` (`if c.strategy == DefaultRetry`) — func values are
  not comparable to each other in Go beyond nil.
- Making `Retry` an interface to "avoid nil": a nil interface value calls just as
  badly, and the constructor still has to substitute.
- Assuming `_ = x` has a side effect.
