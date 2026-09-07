# Build Log Tail Shipper

## Intuition

`range` over a channel returns only when the channel is closed and drained. So any `close` written after such a loop is, by construction, a second close — the panic is not a race, it is a certainty.

## Approach

1. Note that the agent closes the stream; that is what ends the `range`.
2. Note that the shipper is a consumer and owns nothing.
3. Delete the `close(lines)` after the loop.

## Solution

```go
func ShipTail(lines chan string, keep int) []string {
	if keep < 1 {
		for range lines {
		}
		return nil
	}

	tail := make([]string, 0, keep)
	for line := range lines {
		if len(tail) == keep {
			tail = tail[1:]
		}
		tail = append(tail, line)
	}

	// CHANGE CODE BELOW THIS LINE
	// CHANGE CODE ABOVE THIS LINE

	return tail
}
```

## Walkthrough

The agent sends five lines and closes. The shipper's loop keeps a rolling window of the last two and exits when the close arrives. The buggy version then calls `close(lines)` on the already-closed channel and panics — and in the streaming test, that panic happens on the shipper's goroutine while the agent has already retired, so the whole run collapses. Removing the close leaves a consumer that only consumes.

## Pitfalls

- Guarding the close with a comma-ok probe: an extra receive that either does nothing or steals a line, and still fights the owner for the close.
- "Closing to unblock the agent": a closed channel does not unblock a pending send, it panics it.
- Keeping the window with `tail = tail[1:]` *after* appending, which drops the newest line instead of the oldest.
- Changing the parameter to `<-chan string` to make it compile-safe — the right instinct, but it changes the signature the task forbids you to touch.
