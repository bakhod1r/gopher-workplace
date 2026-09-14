# RPC Reply

## Intuition

An unbuffered channel is a rendezvous: the send completes only when a receiver
is there to take the value. That is exactly the wrong contract for a reply
channel, because the receiver is a caller with a timeout — the one participant
in the system that is allowed to leave.

Give the reply channel one slot and the meaning changes from "hand the answer
over" to "leave the answer in the mailbox". The server drops the response in and
moves to the next request whether or not anyone ever collects it. The abandoned
channel is garbage collected with the request.

The capacity must be exactly the number of sends the server makes: one request,
one reply, capacity 1. Nothing is ever queued, so this is not buffering for
throughput — it is decoupling the sender's progress from the receiver's
attention.

## Approach

1. `NewRequest` creates the channel, so it decides the capacity.
2. Make it `make(chan Response, 1)`.
3. `Serve`'s send now always completes, so the loop never stalls.

## Solution

```go
return Request{Key: key, Reply: make(chan Response, 1)}
```

## Walkthrough

- `TestCallGetsItsReply` passes with the bug: while every caller waits, a
  rendezvous works fine. It guards the happy path against a wrong "fix".
- `TestCallGivesUpOnCancel` keeps `Call`'s cancel arms honest.
- `TestAbandonedCallerDoesNotStallTheServer` is the discriminator: one request
  is sent and never collected, and the very next caller must still be answered.
- `TestServerSurvivesManyAbandonedCallers` is the scale form — a timeout storm
  of 2,000 abandoned requests followed by 200 live ones — and it checks the
  served count so the server cannot "recover" by skipping work.
- The goroutine settle proves the callers actually exited rather than being
  parked on a channel nobody will write to.

## Pitfalls

- A `select` with `default` in `Serve` instead: the server stops blocking, but
  now it silently drops replies for callers who are merely slow rather than gone.
- A timeout on the reply send: it works, and it costs the server that timeout on
  every abandoned request — under a storm that is the whole throughput budget.
- Buffering deeply (capacity 8, 64…) — the extra slots are never used, and the
  size hides the fact that the requirement is exactly one send.
- Closing the reply channel from the caller when it gives up: the server then
  panics sending on a closed channel. The caller must not touch a channel the
  server still owns the send side of.
