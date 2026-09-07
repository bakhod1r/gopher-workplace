# Drain the Queue Without Dropping the Message in Your Hand

## Intuition

"Graceful shutdown" is not one behaviour, it is two, and they disagree about the same signal. The *acquisition* side must stop immediately — every message fetched after `SIGTERM` is a message this dying process has no business owning. The *processing* side must be allowed to finish, because a half-run handler means an unacked message, a redelivery, and possibly a duplicated side effect.

So the shutdown context is consumed at exactly one place — the loop guard — and everything below it runs on a context detached from that cancellation. `WithoutCancel` provides the detachment; a `WithTimeout` on top provides the grace period, because "finish your work" cannot mean "take as long as you like" when the orchestrator's `SIGKILL` is thirty seconds out.

## Approach

1. `processed := 0`.
2. Loop forever: `if err := ctx.Err(); err != nil { return processed, err }`.
3. `message, ok := fetch(ctx)`; `if !ok { return processed, nil }`.
4. `handleCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), grace)`; call `handle(handleCtx, message)`; `cancel()` right after.
5. Return on a handler error; otherwise `processed++` and go round again.

## Solution

```go
import (
	"context"
	"time"
)

// Fetch pulls the next message off the queue. It reports ok=false when the
// queue is empty and the consumer may stop.
type Fetch func(ctx context.Context) (message string, ok bool)

// Handle processes one message and acknowledges it. A message whose handler is
// interrupted half-way is redelivered later, so handlers must be allowed to
// finish.
type Handle func(ctx context.Context, message string) error

// DrainQueue runs a queue consumer that shuts down cleanly. Cancelling ctx is
// the signal to stop *taking* work: the loop stops fetching. It is not a signal
// to abandon the message already in flight — that one runs on a context
// detached from the shutdown, bounded by its own grace period, so the broker
// gets an ack instead of a redelivery.
//
// It returns the number of messages handled and why the consumer stopped: nil
// when the queue ran dry, ctx.Err() on shutdown, or the handler's error.
//
// Examples:
//
//	DrainQueue(ctx, empty queue, handle, time.Second)          => 0, nil
//	DrainQueue(ctx, 3 messages, handle, time.Second)           => 3, nil
//	DrainQueue(ctx, queue, handler that trips shutdown, 1s)    => 1, context.Canceled
func DrainQueue(ctx context.Context, fetch Fetch, handle Handle, grace time.Duration) (int, error) {
	processed := 0

	for {
		if err := ctx.Err(); err != nil {
			return processed, err
		}

		message, ok := fetch(ctx)
		if !ok {
			return processed, nil
		}

		handleCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), grace)
		err := handle(handleCtx, message)
		cancel()

		if err != nil {
			return processed, err
		}
		processed++
	}
}
```

## Walkthrough

- **Full drain.** Three messages, three handlers, then a fourth fetch that reports the queue empty — hence four fetches for three messages. The consumer exits with a nil error: running dry is not a failure.
- **Shutdown while handling.** The handler for `order-2` trips the shutdown and still runs to completion, because its context came from `WithoutCancel`; the test asserts `hctx.Err() == nil` for every handler call. The *next* loop guard sees `context.Canceled` and stops — the third message stays on the broker for a healthy replica, and only two fetches ever happened.
- **Poison message.** The handler fails on message two, so `processed` stays at 1 while the error explains the stop. Counting before the handler returned would have claimed an unacked message as done.
- **Already shutting down.** Zero fetches. Pulling a message you have no time to handle is strictly worse than not pulling it.
- Every handler context carries a deadline: detaching threw away the parent's, and the grace period puts a fresh one back.

## Pitfalls

- Passing `ctx` to `handle`: the in-flight message is interrupted at the exact moment shutdown lands, which is when redeliveries and duplicates are born.
- Using `context.Background()` for the grace context — the handler loses the trace and tenant values it needs to write the right rows.
- `defer cancel()` inside the loop: on a queue with a million messages that is a million live timers, all released only when the consumer exits.
- Checking the shutdown after fetching rather than before: you take ownership of a message and then immediately abandon it.
- Treating `ok == false` as an error. An empty queue is the normal way a drain ends.
