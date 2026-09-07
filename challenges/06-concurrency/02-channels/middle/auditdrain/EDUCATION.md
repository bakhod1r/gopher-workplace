# Audit Log Drain On Shutdown

## Intuition

"Shut down" and "throw away the backlog" are different instructions. The shutdown signal only changes how long you are willing to *wait* for the next event: from forever to not at all. That difference is exactly `select` with and without a `default`.

## Approach

1. Outer loop: `select` on `events` (comma-ok) and `stop`.
2. Event arm — append, or return when the stream is closed.
3. Stop arm — enter an inner loop whose `select` has a `default` branch that returns.
4. The inner loop still honours a closed `events` channel, so both endings are covered.

## Solution

```go
func DrainAuditLog(events <-chan string, stop <-chan struct{}) []string {
	var collected []string

	for {
		select {
		case e, ok := <-events:
			if !ok {
				return collected
			}
			collected = append(collected, e)
		case <-stop:
			for {
				select {
				case e, ok := <-events:
					if !ok {
						return collected
					}
					collected = append(collected, e)
				default:
					return collected
				}
			}
		}
	}
}
```

## Walkthrough

Queue holds `a,b,c`, `stop` is already closed. Both arms are ready, so the runtime may pick either — and the result is the same either way. If it picks `events`, `a` is appended and the loop repeats. If it picks `stop`, the inner loop pulls `a`, `b`, `c` in turn, then hits `default` on the empty channel and returns. Nothing is lost, and no ordering assumption is made about which arm wins.

## Pitfalls

- Returning straight from the `stop` arm: every buffered audit event is silently dropped.
- A drain loop without `default` — it blocks forever on an open, empty channel.
- Dropping the comma-ok in the inner `select`: a closed channel then yields infinite `""` events.
- Initialising `collected := []string{}` when the contract asks for `nil` on the empty case.
