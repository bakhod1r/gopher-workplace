# Fan-out Cancel

## Intuition

A blocking send makes the sender's progress depend on the receiver's. In a fan-out loop that dependency is transitive: subscriber 0 being wedged parks `Publish`, so subscribers 1..n never see the update either, and every later `Publish` queues behind the same wall. One paused debugger takes out the config plane.

The buffer is the bus's stated tolerance for lag. Filling it is the signal that this subscriber has exceeded what it was promised — at that point the correct action is to drop *for that subscriber only*, count it, and continue. `select` with `default` is exactly that: attempt the send, and if it cannot proceed right now, take the other branch.

Note the contrast with a drop-oldest queue: there, dropping preserved the newest data for one consumer. Here, dropping preserves *liveness for everyone else*. Same idiom, different reason.

## Approach

1. Replace the blocking send with a non-blocking `select`.
2. On `default`, increment the drop counter.
3. Keep iterating — every subscriber is evaluated independently.

## Solution

```go
select {
case sub <- v:
default:
	b.dropped.Add(1)
}
```

## Walkthrough

- `TestPublishReachesEverySubscriber` passes with the bug: with room in every buffer the blocking send never actually blocks, and `Dropped()` is 0 either way.
- `TestWedgedSubscribersDoNotStopTheBus` is the discriminator — 5_000 updates into 1_000-deep buffers with nobody draining. The buggy version parks on update 1_000 and `publishWithin` reports it as a failure rather than hanging the suite.
- The test then closes the bus and drains each subscriber, asserting it holds `0..999` in order: this catches a "fix" that drops from the wrong end or delivers out of order.
- `Dropped()` is asserted exactly (`subs * (updates - depth)`), so silently swallowing drops or double-counting them both fail.
- `atomic.Int64` keeps the counter honest when `Publish` is called from several goroutines.

## Pitfalls

- Blocking sends in a broadcast loop — the defect here.
- Spawning a goroutine per subscriber per update "so nothing blocks": unbounded goroutines, and the updates arrive out of order.
- Dropping without counting: the system then looks healthy while silently losing config updates.
- Growing the buffer instead of dropping: the wedged subscriber's backlog becomes unbounded memory in the publisher's process.
