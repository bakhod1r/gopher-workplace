# Delivered to a Closed Channel

## The bug

`deliver` sends without consulting the subscription's own state:

```go
select {
case s.C <- msg:
	return true
default:
	return false
}
```

`Sub` carries `mu` and `closed` precisely so that "closed ⇒ no more sends" can be
enforced, and `shutdown` maintains them. The send side never reads them, so a
delivery that arrives after `shutdown` sends on a closed channel — and that
panics, on the publisher's goroutine.

## Why it looks correct

The non-blocking send is exactly right for the *other* hazard this function has to
handle: a subscriber that is behind must be skipped, not waited for, and
`select`+`default` is how you do that. The function looks like it was written with
concurrency in mind, and it was — just for fullness rather than for liveness.

The window is also genuinely small. `Publish` snapshots under the lock and
delivers immediately; the unsubscribe has to land in the microseconds between. On
a laptop, with a test that unsubscribes and *then* publishes, it never fires. In
production, with thousands of connections closing per minute, it fires a few times
a day and looks like flakiness in whichever handler happened to be publishing.

And it is the kind of bug that survives review, because the missing guard is not
visible at the call site: `Publish` did everything right — copied the slice,
released the lock, skipped nothing.

## The fix

Take the subscription's lock and check its state:

```go
func (s *Sub) deliver(msg string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return false
	}
	select {
	case s.C <- msg:
		return true
	default:
		return false
	}
}
```

Now the close and the send are serialised on the same mutex, so the panic is
unreachable: either `shutdown` gets there first and `deliver` returns false, or
`deliver` gets there first and `shutdown` waits for a send that cannot block
(the `default` guarantees it).

The lock is per subscription, so publishers to different subscribers still run
concurrently — this does not reintroduce the broker-wide serialisation that
delivering outside `b.mu` was designed to avoid. And `Unsubscribe` releases `b.mu`
*before* calling `shutdown`, so the two locks are never held in the opposite
order.

## Walkthrough

`TestUnsubscribeBetweenSnapshotAndDelivery` makes the race deterministic. The hook
runs after `Publish` has cloned the subscriber list and before it delivers, and it
unsubscribes the one subscription in that list. Under the bug, the very next
statement sends on a closed channel and the test binary dies with `panic: send on
closed channel`. With the fix, `deliver` sees `closed` and reports 0 delivered.

`TestSurvivingSubscribersStillReceive` pins the rest of the contract: one
subscription dying mid-broadcast must not cost the others their message. An
implementation that bailed out of the loop on the first closed subscription would
pass the panic test and fail this one.

`TestChurnUnderConcurrentPublishing` and `TestManyPublishersOneUnsubscriber` are
the probabilistic backstop — thousands of interleavings under `-race`, which also
catches a "fix" that reads `s.closed` without holding `s.mu`.

## Pitfalls

- Reading `s.closed` unlocked before the send: a data race, and the window is
  merely narrower — the close can still land between the check and the send.
- `recover()` in the publisher: it converts a panic into a swallowed one, leaves
  the broadcast half-done, and hides the real problem.
- Not closing the channel at all so sends stay safe: subscribers ranging over `C`
  then never see the loop end, which trades a crash for a goroutine leak.
- Taking the *broker's* lock in `deliver`: safe, and it undoes the reason delivery
  happens outside the lock — one slow subscriber freezes the broker again.
- Holding `b.mu` while calling `shutdown` in `Unsubscribe`, then taking `s.mu` in
  `deliver` while a publisher holds… nothing. Fine here, but nest the two locks in
  both directions and it deadlocks.
- Using a blocking send inside the lock: `shutdown` would then wait behind a
  subscriber that never drains.
