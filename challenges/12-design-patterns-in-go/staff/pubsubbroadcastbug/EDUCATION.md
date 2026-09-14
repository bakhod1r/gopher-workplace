# Broadcast at the Speed of the Sum

## The bug

`Publish` runs the handlers one after another, inside the broker's lock:

```go
b.mu.Lock()
defer b.mu.Unlock()
…
for _, s := range b.subs[topic] {
	s.handler(msg)     // user code, serial, under the lock
	n++
}
```

Two problems in one loop. The handlers are independent but run sequentially, so a
broadcast costs the *sum* of their latencies. And they run while `b.mu` is held,
so for the whole of that sum nobody can subscribe, unsubscribe, count, or publish
anything at all.

## Why it looks correct

It is the shortest correct-looking implementation, and it *is* correct in every
functional sense: every handler runs exactly once, with the right message, and
`Publish` returns only when delivery is complete.

Holding the lock across the loop also looks like the careful choice. It rules out
the subscriber list changing mid-iteration — a real hazard, given `Unsubscribe`
shifts the slice in place — so the code reads as deliberately conservative rather
than accidentally serial.

And with fast handlers it is fine. The bug scales in with handler latency and
subscriber count, both of which grow one team at a time. Nothing changes in the
broker; the sixth subscriber just makes the publisher 50ms slower than the fifth
did.

## The fix

Snapshot under the lock, deliver outside it, join before returning:

```go
func (b *Broker) Publish(topic, msg string) (int, error) {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return 0, ErrClosed
	}
	subs := slices.Clone(b.subs[topic])
	b.mu.Unlock()

	var wg sync.WaitGroup
	for _, s := range subs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.handler(msg)
		}()
	}
	wg.Wait()
	return len(subs), nil
}
```

The lock now covers two map reads. `slices.Clone` matters as much as the
goroutines: without it the range would walk the broker's own slice after
unlocking, and `Unsubscribe`'s in-place `append` shift would be a data race.

The `WaitGroup` keeps `Publish` synchronous — callers still know the broadcast is
finished when it returns — while the cost becomes the slowest handler rather than
the total.

## Walkthrough

`TestBroadcastCostIsNotTheSumOfHandlers` is the time dial: eight 50ms handlers.
Serial delivery needs 400ms and blows the 200ms ceiling; concurrent delivery
finishes in a little over 50ms. The ceiling is deliberately loose — this is a
scaling assertion, not a benchmark, and it must not be flaky on a busy CI box.

`TestSlowHandlerDoesNotBlockTheBroker` is the lock dial, and it is the one that
matters for the incident. A handler parks inside delivery; meanwhile another
goroutine subscribes to a *different* topic and counts it. Under the bug that
goroutine is stuck on `b.mu` until the handler returns — the health check times
out, and the broker looks dead.

`TestUnsubscribeDuringPublishIsSafe` is why the clone is not optional. It runs
publishes and unsubscribes together with `-race`; a version that dropped the lock
but kept ranging `b.subs[topic]` fails here even though it passes both dials.

## Pitfalls

- Dropping the lock but keeping the serial loop: fixes the freeze, leaves the
  latency.
- Going concurrent while still holding the lock: the handlers overlap, but every
  other broker operation is still blocked for the duration.
- Ranging `b.subs[topic]` after unlocking without cloning — a data race with
  `Unsubscribe`.
- Firing the goroutines and returning immediately (no `WaitGroup`): fast, and it
  changes the contract; the caller no longer knows when delivery finished, and a
  test that publishes then asserts sees nothing.
- One goroutine per handler on a topic with thousands of subscribers — for a
  broadcast this size it is right; at that scale, bound it with a worker pool.
- Recovering panics per handler, or not: worth deciding deliberately, since one
  panicking handler now takes down a goroutine the broker started.
- Assuming `n` should still be counted inside the loop; with the fan-out, the
  count is simply the length of the snapshot.
