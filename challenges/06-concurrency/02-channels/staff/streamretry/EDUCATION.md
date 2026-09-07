# Resumable Export Stream

## Intuition

Channels have no idempotent close and no "is it closed?" query, and both omissions are deliberate. They force you to answer a design question instead of a runtime one: **who owns this channel, and for how long?**

Here the answer is written into the API. The consumer ranges over `out` until it closes, and it expects to see chunks from every attempt. So the channel's lifetime is the whole `Stream` call, and the only correct place for the close is where that call ends.

The planted code answers the question one scope too narrowly — it treats the channel as belonging to an *attempt*. On a first-time success nothing goes wrong, which is why it survives every happy-path test. The moment an attempt fails, the loop closes the channel and comes back for another go, and the retry's first send panics: "send on closed channel". Not a wrong value, not a slow path — an immediate crash of the whole process, on the failure path, which is the path that only ever runs in production.

## Approach

1. Close once, at the end of the operation. `defer close(out)` at the top of the block covers every return path, including the exhausted one.
2. Let the loop run `produce` per attempt and return `nil` on the first success.
3. Return `ErrExhausted` after the loop when no attempt succeeded — the deferred close still runs.

## Solution

```go
// Package streamretry — Gopher Workplace challenge.
package streamretry

import "errors"

// Chunk is one block of a streamed export.
type Chunk struct {
	Offset int
	Bytes  int
}

// ErrExhausted is returned when every attempt failed.
var ErrExhausted = errors.New("streamretry: all attempts failed")

// Stream runs produce until it succeeds or attempts are exhausted, forwarding
// every chunk it emits to out. A failed attempt is retried from the beginning,
// so the consumer may see chunks from more than one attempt. out is closed
// exactly once, when Stream is finished with it — whether it succeeded or not.
//
// Examples:
//
//	produce succeeds first time  => its chunks, then out closes, nil error
//	produce fails then succeeds  => both attempts' chunks, then out closes
//	every attempt fails          => out closes and ErrExhausted is returned
func Stream(attempts int, produce func(attempt int, out chan<- Chunk) error, out chan<- Chunk) error {
	if attempts < 1 {
		attempts = 1
	}

	defer close(out)

	for a := 1; a <= attempts; a++ {
		if err := produce(a, out); err == nil {
			return nil
		}
	}
	return ErrExhausted
}
```

## Walkthrough

- `first_attempt_succeeds` passes under the planted code: one attempt, one close, no retry. That single row is the whole reason the bug ships.
- `one_retry` is the smallest failing case. Attempt 1 emits four chunks, returns `errFlaky`, and the loop closes `out`. Attempt 2 begins and its first `out <- Chunk{…}` panics, taking the test binary down — the loudest possible failure, and one that never appears until upstream misbehaves.
- `all_attempts_fail` pins the other half of the contract: even when nothing succeeded, the consumer must see a closed channel, and the chunks emitted by the failed attempts are still delivered. With `defer`, the exhausted return closes exactly as the success return does.
- `TestRetryDoesNotCloseTwice` sweeps 1, 2, 3 and 5 failures and checks the chunk count is `chunks × attempts` — so a fix that suppresses the retries, or drops a failed attempt's output, is caught too.
- `TestScaleAndGoroutineCeiling` streams 50,000 chunks twice through a 256-slot buffer with `runtime.NumGoroutine()` bounded, ruling out a per-attempt goroutine-and-forwarder design as a way to dodge the ownership question.
- `TestAllocationBudget` keeps the retry loop free of per-chunk cost.

## Pitfalls

- **`close(out)` inside the retry loop.** The planted defect: correct exactly once, fatal on the first retry.
- **A `closed bool` guard around the close.** It removes the panic and leaves the design wrong — after the first attempt the channel is shut and the retry's sends panic anyway.
- **`recover()` around the send.** You cannot recover a send-on-closed into a delivered chunk; the export is silently truncated.
- **A fresh channel per attempt.** The signature hands you the consumer's channel; you cannot swap it, and the consumer would stop at the first close regardless.
- **Not closing at all on the exhausted path.** The consumer's `for range out` then blocks forever — a hang instead of a crash.
- **Closing from `produce`.** The producer does not know whether another attempt is coming; ownership sits with `Stream`.
- **Testing only the success path.** Every close bug in this shape hides behind a first-time success.
