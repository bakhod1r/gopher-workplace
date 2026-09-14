# Price Tick Coalescer

## Intuition

A buffered channel queues; a conflating stage overwrites. The trick is that "do I have something to send?" does not need an `if` around the `select` — a nil channel already means "this arm can never fire". Assigning `out` or `nil` to a variable is the state machine.

## Approach

1. Create `out` and one goroutine with `defer close(out)`.
2. Hold `pending Quote` plus `ready chan Quote`, nil while there is nothing to send.
3. `select`: a comma-ok receive from `in`, and a send `ready <- pending`.
4. Receive → overwrite `pending`, set `ready = out`. Send → `ready = nil`.
5. On close, send `pending` if `ready != nil`, then return.

## Solution

```go
func CoalesceQuotes(in <-chan Quote) <-chan Quote {
	out := make(chan Quote)

	go func() {
		defer close(out)

		var (
			pending Quote
			ready   chan Quote // nil until there is something to send
		)

		for {
			select {
			case q, ok := <-in:
				if !ok {
					if ready != nil {
						out <- pending
					}
					return
				}
				pending, ready = q, out
			case ready <- pending:
				ready = nil
			}
		}
	}()

	return out
}
```

## Walkthrough

Nobody is reading `out`, so the send arm is never ready even though `ready` is non-nil. Tick 1 becomes pending, tick 2 overwrites it, tick 3 overwrites again — memory stays at one quote no matter how fast the feed runs. `in` closes with `ready` set, so the goroutine blocks on `out <- pending` until the UI finally reads, delivers tick 3, and closes. With a consumer that keeps up, the send arm fires between every receive, so it sees all three.

## Pitfalls

- Starting with `ready = out`: before the first tick arrives the stage would offer a zero-value `Quote{}` that never came from the feed.
- Forgetting `ready = nil` after a send — the same tick is delivered again and again.
- Skipping the flush on close, which loses the newest price exactly when it matters.
- Reaching for a buffered channel instead: it queues stale ticks rather than dropping them, which is the opposite of the requirement.
