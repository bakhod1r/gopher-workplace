# Audit Relay Stage

## Intuition

`select` with a `default` never blocks — which is precisely the problem. On an unbuffered channel the send arm is only ready when a receiver is *already parked* on the other side. The consumer here spends most of its time appending to a slice, so most of the time nothing is parked, the `default` fires, and the event is thrown away.

This is not an intermittent race. It is a deliberate "try once and give up" written into a stage whose contract is "lose nothing".

## Approach

1. Replace the non-blocking `select` with a plain send: `relayed <- tag(e)`.
2. The send now blocks until the sink is ready, which is back pressure — the relay runs at the sink's rate.
3. Termination is unchanged: the source closes `src`, the relay's `range` ends, the deferred `close(relayed)` ends the consumer's loop.

## Solution

```go
// Package relaydropsvalues — Gopher Workplace challenge.
package relaydropsvalues

// RelayEvents streams the ingest feed through a relay stage that tags every
// event for the downstream sink, and returns everything the sink received.
//
// The relay must not lose events: the sink is an audit stream, and back
// pressure is the correct response to a slow consumer.
//
// Examples:
//
//	RelayEvents(["a" "b"], tag) => ["t:a" "t:b"]
//	RelayEvents(["a"], tag)     => ["t:a"]
//	RelayEvents(nil, tag)       => []
func RelayEvents(events []string, tag func(string) string) []string {
	out := []string{}
	if len(events) == 0 {
		return out
	}

	src := make(chan string)
	go func() {
		defer close(src)
		for _, e := range events {
			src <- e
		}
	}()

	relayed := make(chan string)
	go func() {
		defer close(relayed)
		for e := range src {
			relayed <- tag(e)
		}
	}()

	for e := range relayed {
		out = append(out, e)
	}
	return out
}
```

## Walkthrough

- The small cases pass in both versions often enough to look fine: with one or two events the consumer is usually already parked on the receive when the relay sends.
- `TestRelayEventsLosesNothing` streams 5 000 events. The consumer appends between receives, so the relay repeatedly finds nobody waiting and drops the event; the returned slice comes back far short and the assertion says why.
- With the blocking send, the relay simply waits for the consumer. The pipeline runs at the sink's pace, no event is lost, and the ordering is unchanged because each stage is a single goroutine.
- `no_events` never enters the loop at all, so both versions return `[]string{}` — the guard, not the relay, handles it.

## Pitfalls

- Adding a `default` that logs the drop: now you have a lossy audit stream *and* a log spam problem.
- Buffering `relayed` to hide the loss: it fills up and the drops come back, just later and less predictably.
- Using a non-blocking send to "avoid deadlocks": the deadlock risk here is zero — the consumer ranges until close — and losing data is a strictly worse failure than blocking.
- Keeping the `select` but adding a `case <-done:` arm: that is the right pattern when there *is* a cancellation signal; a bare `default` is not a cancellation signal.
