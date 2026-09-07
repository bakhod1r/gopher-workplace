# Express Checkout Lane Splitter

## Intuition

Splitting is routing with two destinations, and the fact that a single goroutine owns both outputs makes the close protocol trivial: whoever sends is whoever closes, and here that is one goroutine, so two stacked `defer`s cover every exit path.

## Approach

1. Create two bidirectional channels, `fast` and `slow`.
2. Start one goroutine; `defer close(fast)` and `defer close(slow)` immediately.
3. `range` the input and send on the lane the `Express` flag picks.
4. Return the two channels; the named results narrow them to receive-only.

## Solution

```go
func SplitByPriority(orders <-chan Order) (express, standard <-chan Order) {
	fast := make(chan Order)
	slow := make(chan Order)

	go func() {
		defer close(fast)
		defer close(slow)

		for o := range orders {
			if o.Express {
				fast <- o
			} else {
				slow <- o
			}
		}
	}()

	return fast, slow
}
```

## Walkthrough

`o1` is express, so it goes to `fast` and the splitter blocks until an express worker takes it. `o2` is standard and waits for the standard group — which is exactly why both lanes must be consumed concurrently. `o3` follows `o1` on the express lane, preserving that lane's order. The input closes, `range` ends, and the two deferred closes end both worker loops, empty lanes included.

## Pitfalls

- Consuming the lanes one after the other: the splitter blocks on the first order of the lane you are not reading yet, and both sides wedge.
- Closing only the lane that received something, leaving the other group's `range` waiting forever.
- Returning `chan Order` instead of `<-chan Order`, which invites a consumer to close a lane the splitter still writes to.
- Buffering the lanes to "avoid the deadlock" — it only postpones it until the buffer fills, and hides the real design requirement.
