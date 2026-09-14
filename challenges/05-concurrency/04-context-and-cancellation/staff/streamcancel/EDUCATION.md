# Stream Cancel

## Intuition

`out <- row` on an unbuffered channel parks the goroutine until a receiver arrives. When the subscriber disconnects, no receiver ever will — and nothing about cancellation can wake a goroutine that is parked on a send. Checking `ctx.Err()` at the top of the loop does not help either: control never reaches the top of the loop again.

So the publisher stays parked forever, holding the row slice, the goroutine, and — in the real system — the database cursor behind it. One leak per disconnect, and disconnects are the normal case for a browser.

Making the send an arm of a `select` alongside `ctx.Done()` is the whole fix: whichever becomes possible first wins, so a disconnected subscriber releases the publisher immediately.

## Approach

1. Wrap the send in a `select`.
2. Add a `ctx.Done()` arm that returns.
3. Return the number of rows published so far, so the caller can log the partial stream.

## Solution

```go
select {
case out <- row:
case <-ctx.Done():
	return published
}
```

## Walkthrough

- `TestPublishStreamsEveryRow` passes with the bug: with a buffered channel and a live subscriber, no send ever blocks.
- `TestSubscriberDisconnectStopsTheStream` is the discriminator — five million rows, an unbuffered channel, and a subscriber that leaves after ten. The bounded wait reports the parked publisher instead of hanging.
- The same test asserts the returned count is short of the total, so a fix that keeps publishing and merely returns early still fails.
- `TestDeadlineStopsTheStream` covers deadlines, and `TestManyDisconnectsLeakNothing` runs 500 connect/disconnect cycles with a goroutine settle — one leaked publisher per cycle is exactly the production shape.
- Returning `published` rather than `0` keeps the accounting: partial streams are normal and are logged as such.

## Pitfalls

- Blocking sends in cancellable code — the defect here.
- Checking `ctx.Err()` before the send: correct only until the send blocks, which is the case that matters.
- Buffering `out` to avoid blocking: it postpones the park until the buffer fills, and buys memory in exchange.
- Returning zero on cancellation: the caller can no longer tell a stream that sent nothing from one that sent a million rows.
