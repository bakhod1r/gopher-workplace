# Result Publish

## Intuition

Cancelling a context does not stop a goroutine. Go has no way to kill one. All `<-ctx.Done()` does is let the *waiter* stop waiting — the work goroutine carries on, finishes its job, and tries to hand back a result to a caller that returned long ago.

With an unbuffered channel that hand-back is a rendezvous: the send blocks until a receiver shows up, and no receiver ever will. The goroutine, its stack, and everything its closure captured are pinned for the life of the process. One per cancelled request.

A single-slot buffer turns the rendezvous into a drop-box. The producer deposits its result and exits; if nobody collects it, the channel and the value are garbage collected together. This is the standard shape for "run work, take the first of result-or-cancellation".

## Approach

1. Give the result channel capacity 1 — exactly one value will ever be sent.
2. Leave the `select` alone: it is already correct, returning the result or `ctx.Err()`.
3. Nothing else changes. The fix is one character of capacity, which is why it survives review.

## Solution

```go
func Fetch(ctx context.Context, work func() string) (string, error) {
	out := make(chan string, 1)

	go func() {
		out <- work()
	}()

	select {
	case v := <-out:
		return v, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}
```

## Walkthrough

- Both functional cases pass with the bug: the happy path has a live receiver, and the cancelled path returns the right error before anyone notices the stranded goroutine.
- `TestAbandonedWorkersExit` forces the interleaving deterministically rather than with sleeps: the context is cancelled *before* `Fetch` is called, and the work function parks on a release gate, so publication is guaranteed to happen after the caller has given up.
- The test then confirms all 20_000 work functions actually started, closes the gate, and settles on the goroutine count with a bounded yield loop.
- With the bug, all 20_000 goroutines are blocked on the send and the count never comes down; the settle loop reports it instead of hanging the suite.

## Pitfalls

- `select { case out <- work(): case <-ctx.Done(): }` — also correct, but note `work()` is evaluated *before* the select, so it does not shorten the work; the buffered channel is simpler.
- Sizing the buffer by the number of possible senders and getting it wrong: here exactly one value is ever sent, so 1 is right.
- Closing `out` from the caller side to "unblock" the sender: that panics the sender instead.
- Trusting a passing race detector run — a blocked goroutine is not a data race, and `-race` says nothing about it.
