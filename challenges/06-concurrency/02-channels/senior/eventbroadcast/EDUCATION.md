# Chat Room Broadcast

## Intuition

`close` is a one-time, stream-wide announcement: "nothing will ever be sent here again". The buggy code makes that announcement after the very first delivery to each inbox, so the second event has nowhere to go and the runtime panics.

## Approach

1. Follow the sends: the outer loop is over events, the inner over inboxes, so an inbox is written once per event.
2. An inbox is only finished when the *outer* loop is finished.
3. Delete the premature `close` inside the inner loop; the existing close loop after the sends is already correct.

## Solution

```go
func Broadcast(events []string, inboxes []chan string) {
	for _, event := range events {
		for _, inbox := range inboxes {
			inbox <- event
			// CHANGE CODE BELOW THIS LINE
			// CHANGE CODE ABOVE THIS LINE
		}
	}

	for _, inbox := range inboxes {
		close(inbox)
	}
}
```

## Walkthrough

With two events and two inboxes, the buggy version delivers `e1` to inbox 0 and closes it, delivers `e1` to inbox 1 and closes it, then comes back around for `e2` and panics with "send on closed channel" on the first send. With the inner close removed, all four sends land in the buffers and the trailing loop closes both inboxes exactly once — so both subscribers see `e1 e2` and then their `range` loops end.

## Pitfalls

- Guarding the inner close with `if event == events[len(events)-1]`: it works, and it hides the fact that the close simply belongs outside the loop.
- Removing the *trailing* close instead: no panic, but every subscriber's `range` blocks forever.
- Recovering from the panic in `Broadcast`: a send on a closed channel means the design is wrong; recovering just loses events silently.
- Closing an inbox from the subscriber side after it drains — the broadcaster owns the send end, so it owns the close.
