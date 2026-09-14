# The Metrics Sink That Stopped the World

## The bug

The fan-out loop uses a plain send:

```go
for _, s := range b.subs[topic] {
	s.C <- msg
	st.Delivered++
}
```

`s.C <- msg` on a full buffer parks the publisher until somebody receives. The
documented policy — drop when the subscriber is behind — is never implemented;
`st.Dropped` is only ever zero, and `Sub.dropped` is never written at all.

## Why it looks correct

It reads like the obvious loop, and it is correct for as long as subscribers keep
up, which is nearly always. `SubBuffer` gives four messages of slack, so a
subscriber has to be genuinely stuck — not merely slow — before anything shows.
In tests, the consumer is a goroutine that always drains.

Two details make the production failure much worse than "the publisher waits".
First, the send happens **inside the fan-out loop**, so a single stalled
subscriber also stops every subscriber after it in the slice. Second, it happens
**while holding `b.mu`**, so `Subscribe`, `Count` and `Close` block behind it too:
the parked goroutine takes the whole broker, and every request handler that
publishes joins the queue. A best-effort metrics feed becomes the process's
critical path.

## The fix

Make the send non-blocking, and record the loss:

```go
var st Stats
for _, s := range b.subs[topic] {
	select {
	case s.C <- msg:
		st.Delivered++
	default:
		s.dropped++
		st.Dropped++
	}
}
return st, nil
```

`select` with a `default` attempts the send and gives up immediately if it cannot
proceed. Nothing else changes: order, fan-out and the closed-broker check stay as
they were, and the publisher's cost is now bounded by the number of subscribers
rather than by the slowest one.

## Walkthrough

`TestFullBufferDropsInsteadOfBlocking` fills the buffer with nobody receiving and
then publishes once more. With the bug the call never returns — the test's
`publishWithin` helper catches it with a timer and reports it as a failure instead
of hanging the suite. With the fix it returns immediately with
`{Delivered: 0, Dropped: 1}`, and the four queued messages are untouched: dropping
means *this* message is lost, not the backlog.

`TestSlowSubscriberDoesNotStallTheOthers` is the isolation property. The stalled
subscriber is first in the slice, so a blocking send never reaches the healthy
one. With the fix the loop skips the stalled subscriber and delivers to the
healthy one in the same call.

`TestDrainingLetsDeliveryResume` shows dropping is not a state. Receiving one
message frees a slot, and the next publish delivers normally — the policy is
evaluated per message, not latched per subscriber.

## Pitfalls

- Dropping the *whole publish* when one subscriber is full: the others were fine.
- Evicting the oldest message to make room (`<-s.C` then send): that is a
  different documented policy, and it silently changes what subscribers see.
- Doing the non-blocking send but forgetting `s.dropped++`, leaving the loss
  invisible in exactly the situation you will need to explain later.
- Adding a timeout (`case <-time.After(…)`) instead of `default`: it still blocks,
  just for a bounded time — multiplied by every subscriber, and still under the
  lock.
- Copying the subscriber slice and publishing outside the lock to "fix the
  contention": that addresses the symptom and leaves a blocking send in the
  fan-out.
- Making `Sub.C` unbuffered and relying on `default`: every subscriber then drops
  unless a receiver is parked at that instant.
- Testing only the returned `Stats`. The property that matters here is that
  `Publish` returns at all.
