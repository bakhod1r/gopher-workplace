# Reply Window

## Intuition

An unbuffered channel is a rendezvous: the send completes only when a receiver is there for it. That is fine when both sides are committed to the exchange — and the whole problem here is that one side is *not*. The caller has a timeout, and once it fires the caller returns, never receives, and is unreachable. The worker's `r.reply <- r.key * 2` then parks forever.

Because the worker is serialised, that single parked send is an outage: no later request is ever taken off `b.reqs`, every subsequent caller times out, and `Stop` blocks in `wg.Wait()`.

Giving the reply channel a capacity of one converts the rendezvous into a hand-off. The worker deposits the answer and moves on, whether or not anybody comes back for it. The unread value is garbage-collected with the channel — one caller, one slot, no coordination.

## Approach

1. Allocate the reply channel with capacity 1: `make(chan int, 1)`.
2. Nothing else changes — the sender always has room, so no send can block.
3. The abandoned answer is simply collected as garbage.

## Solution

```go
reply := make(chan int, 1)
```

## Walkthrough

- `TestAskAnswersAndTimesOut` passes with the bug: every caller is present for its answer, so the rendezvous succeeds.
- `TestAbandonedCallerDoesNotWedgeTheBroker` is the discriminator — a 1ms timeout against 30ms of work guarantees the caller is gone when the answer is ready, and the *next* lookup is what exposes the wedged worker.
- The pressure test walks 2_000 abandoned callers past the worker; with the bug the very first one is already fatal, and the assertion names the symptom a real operator would see.
- Every wait is bounded: `askWithin` and `stopWithin` run on side goroutines with hard timeouts, because the failure mode here is a permanent block.

## Pitfalls

- Making the reply channel unbuffered "because the caller always waits" — it does not; that is what a timeout means.
- Sizing the buffer by the number of in-flight requests: the size that matters is per reply channel, and it is exactly 1.
- Having the worker `select` on the send with a timeout: it works, but it makes the worker's throughput hostage to callers' deadlines.
- Closing the reply channel from the caller on timeout: the worker would then panic sending on a closed channel.
