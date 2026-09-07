# Presence Fan-out

## Intuition

Deleting the map entry stops *future* deliveries, which is only half of what a disconnect means. The client's goroutine is parked in `for range ch`, and a range ends on one thing only: the channel being closed. The hub has just dropped its own reference, so nothing will ever close it — the goroutine, its stack, and the socket it was serving are held until the process dies.

The hub is the sender, so the hub is the party allowed to close. The lookup before the close is what makes a repeated `Unsubscribe` safe: without it, the second call closes an already-closed channel and panics, and a disconnect arriving twice is entirely ordinary.

Both steps happen under the mutex that `Publish` also takes, so no goroutine can be mid-send on a channel that is being closed.

## Approach

1. Look the subscription up; return if it is already gone.
2. Delete the entry so no further updates are delivered.
3. Close the channel so the client's range ends.

## Solution

```go
ch, connected := h.subs[id]
if !connected {
	return
}

delete(h.subs, id)
close(ch)
```

## Walkthrough

- `TestPublishReachesEveryClient` passes with the bug: broadcasting was never broken.
- `TestUnsubscribeEndsTheStream` is the discriminator, bounded so the parked goroutine is reported rather than hung on, and it names the cost — a goroutine and a socket per disconnect.
- `TestUnsubscribedClientGetsNoMoreUpdates` ranges over the disconnected client's channel to drain it, which only terminates once the channel is closed, and checks the remaining client still receives.
- `TestUnsubscribeTwiceIsHarmless` is what forces the lookup: a bare `close` would panic here.
- `TestChurnLeavesNothingRunning` runs 2_000 connect/publish/disconnect cycles and settles the goroutine count — the shape a real presence service sees every second.
- Holding the mutex across the close is deliberate: `Publish` sends under the same lock, so a send can never race the close.

## Pitfalls

- Removing a subscription without closing its channel — the defect here.
- Closing without checking the map: the second `Unsubscribe` panics with `close of closed channel`.
- Letting the client close its own channel: the hub would then panic on its next send.
- Closing outside the lock: `Publish` may be mid-`select` on that exact channel.
