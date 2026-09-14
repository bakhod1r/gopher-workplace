# Audit Record Shipper

## Intuition

Closing a channel is the loop's *epilogue*, not a statement you can drop in the middle of an iteration. The sentinel branch closes the sink and then hands control straight back to the loop, which cheerfully tries to send the next record into a channel that is already closed.

## Approach

1. The sentinel means "stop shipping", which is loop control.
2. Replace `close(sink); continue` with `break`.
3. The existing `close(sink)` after the loop then runs exactly once, on every path.

## Solution

```go
	for _, record := range records {
		if record == EndOfStream {
			// CHANGE CODE BELOW THIS LINE
			break
			// CHANGE CODE ABOVE THIS LINE
		}
		sink <- record
	}

	close(sink)
```

## Walkthrough

Page `r1, <eos>, r2`: the buggy version sends `r1`, hits the sentinel, closes the sink, then loops on to `r2` and panics with "send on closed channel". Even a page ending exactly on the sentinel is broken — the trailing `close(sink)` fires on an already-closed channel and panics with "close of closed channel". `break` exits the loop at the sentinel, leaves `r2` unsent, and lets the single trailing close finish the shipment cleanly.

## Pitfalls

- `return` in place of `break`: it stops the sends, and now the sink is never closed at all, so the consumer's `range` hangs.
- Keeping `close(sink)` in the branch and deleting the trailing one — pages without a sentinel then never close the sink.
- Tracking a `closed bool` to make the second close a no-op; that hides two bugs instead of removing one.
- Sending the sentinel through and letting the consumer filter it: it changes the contract the consumer was written against.
