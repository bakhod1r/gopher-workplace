# The Fan-Out That Kept Working After The Answer

## Intuition

`close(done)` is a broadcast, not an interrupt. Every goroutine that wants to stop has to notice the broadcast and then leave. The worker loop does the noticing — the `select` fires on `<-done` the moment it is closed — but the case body is empty, so the worker falls straight through and calls the predicate anyway. The check costs a poll per item and buys nothing.

## Approach

1. Keep the non-blocking `select` so a worker with pending work is never stalled.
2. In the `<-done` case, return from the worker goroutine.
3. Leave the `default` case empty so an undecided search proceeds normally.

## Solution

```go
select {
case <-done:
	return
default:
}
```

## Walkthrough

The scale test loads 200000 items into `in` and starts 4 workers with a predicate that matches item 0 and counts its own calls. A worker takes item 0, `pred` returns true, the item goes into `found`, and the worker returns. `FindFirst` receives it and closes `done`.

With the fix, the three remaining workers see `done` on their next iteration and return. The predicate ends up running on a few thousand items at most — inside the 20000 budget — and the test passes.

With the bug, those three workers never leave the loop. `in` is already full and closed, so they drain all 200000 items and `pred` runs the full 200000 times. The answer is still `0, true`; only the work counter shows the difference. That is why `TestFindsAMatch` and `TestNoMatch` pass with the bug in place.

## Pitfalls

- Making the receive blocking (dropping `default`): a worker would then park on `done` on every item and the search would never progress.
- Using `break` instead of `return`: `break` inside a `select` leaves the `select`, not the `for` — the worker keeps going and the bug survives.
- Closing `in` from the consumer side to stop the workers: the producer goroutine is still sending, and a send on a closed channel panics.
