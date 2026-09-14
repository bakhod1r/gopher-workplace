# Held Until The Function Returns

## Intuition

`defer` schedules work for the end of the *function*, not the end of the loop body. A `defer` inside a loop therefore turns "one resource at a time" into "all n resources at once, released in a burst at the end".

## Approach

1. Release the resource at the end of the iteration instead of deferring it.

## Solution

```go
r.Close()
```

When the body has early returns or can panic, wrap it in a closure instead, so
`defer` still has a function boundary to fire at:

```go
func() {
	r := t.Open()
	defer r.Close()
	// work
}()
```

## Walkthrough

With `defer` in the loop, `ProcessAll(t, 100)` opens 100 resources and closes none until it returns, so the peak is 100 — and the deferred-call list itself grows with the loop. Calling `Close` directly keeps the peak at 1, which is what the pool was sized for. The tests still check the open count is zero at the end, so the fix cannot be "drop the close".

## Pitfalls

- Believing the code is correct because the final open count is zero; the bug is the peak, not the total.
- Ignoring the error from `Close` on a write path, where it is where the flush failure surfaces.
- Wrapping in a closure but forgetting the closure is where the early `return` now goes.
