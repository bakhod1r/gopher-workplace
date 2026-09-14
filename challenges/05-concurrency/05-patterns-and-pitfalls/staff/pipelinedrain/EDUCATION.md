# Pipeline Drain

## Intuition

Go's cancellation is cooperative, which is usually discussed in the downstream direction: a worker must *look* at `ctx.Done()`. This puzzle is the upstream half of the same rule. A producer that does not watch a context has exactly one way to finish — send everything, then close — so the only way to release it is to keep receiving until it does.

The planted `stop` does nothing, so a cancelled stage returns immediately and the reader is left parked on its next send. Forever: nothing will ever receive again. Each abandoned import leaks a goroutine, the channel, the reader's buffers and the open file behind it.

Draining is not "finishing the work" — the records are discarded. It is cleanup, and it belongs on the cancellation path just like closing a file would.

## Approach

1. On cancellation, keep receiving from `in` until it closes.
2. Discard what arrives — the import is over.
3. Then return, letting `defer close(out)` end the stage.

## Solution

```go
// stop runs when the import is cancelled, before the stage returns: the
// legacy reader only finishes once its channel has been drained.
stop := func(in <-chan int) {
	for range in {
	}
}
```

## Walkthrough

- `TestFilterForwardsMatchingRecords` passes with the bug: without cancellation the stage drains `in` naturally by running to completion.
- `TestCancelledStageLetsTheReaderFinish` is the discriminator — cancel after 5 of 10_000 records, then wait for the reader's own `done` channel under a bound.
- The test also settles the goroutine count, so a fix that drains but never returns would still fail.
- `TestManyCancelledImportsLeakNothing` repeats the abandonment 300 times, which is what turns one parked goroutine into an observable leak.
- The `select` arms around both the receive *and* the send were already correct; the defect is only in what happens after the stage decides to stop.

## Pitfalls

- Returning from a cancelled stage without draining a non-cancellable upstream — the defect here.
- Draining before checking whether the upstream can be cancelled: for a producer that does watch `ctx`, cancelling is enough and draining just wastes time.
- Draining with `for { <-in }`: never ends, because a closed channel yields zero values forever; `for range` stops at the close.
- Closing `in` from this stage to "unblock" the reader: a receiver must never close a channel — the reader would panic on its next send.
