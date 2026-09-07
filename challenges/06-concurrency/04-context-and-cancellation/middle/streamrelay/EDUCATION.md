# Never Block on the Feed Alone

## Intuition

Any blocking operation in a long-lived server is a potential leak, and `select` with `<-ctx.Done()` is how Go turns a blocking operation into a cancellable one. The relay has exactly two things it is waiting for — the next event and the subscriber's departure — and it must wait for both simultaneously, because either can come first and the quiet case (no events, gone subscriber) is the common one.

There is a second, subtler point: `select` chooses uniformly at random among *ready* arms. If the feed still has buffered events and the context is already done, both arms are ready and the loop's behaviour becomes a coin flip. Checking `ctx.Err()` before the select makes the priority explicit — a departed subscriber always wins — and makes the function's behaviour reproducible.

## Approach

1. `delivered := 0`, then loop forever.
2. `if err := ctx.Err(); err != nil { return delivered, err }`.
3. `select { case event, ok := <-feed: ...; case <-ctx.Done(): return delivered, ctx.Err() }`.
4. `!ok` means the feed closed: `return delivered, nil`.
5. `push(ctx, event)`; return its error on failure, otherwise `delivered++`.

## Solution

```go
import (
	"context"
)

// PushEvent writes one server-sent event to the subscriber's connection and
// flushes it.
type PushEvent func(ctx context.Context, event string) error

// RelayEvents pumps a live event feed to one SSE subscriber until either the
// feed closes or the subscriber goes away. The loop must never block on the
// feed alone: an idle feed with a disconnected subscriber would pin a goroutine
// and a connection for as long as the process lives, which is how an SSE
// endpoint quietly runs a server out of file descriptors.
//
// It returns how many events were delivered and why the relay stopped: nil when
// the feed closed, ctx.Err() when the subscriber went away, or the writer's own
// error.
//
// Examples:
//
//	RelayEvents(ctx, closed empty feed, push)         => 0, nil
//	RelayEvents(ctx, feed of 3 events then closed, push) => 3, nil
//	RelayEvents(cancelled ctx, feed, push)            => 0, context.Canceled
func RelayEvents(ctx context.Context, feed <-chan string, push PushEvent) (int, error) {
	delivered := 0

	for {
		if err := ctx.Err(); err != nil {
			return delivered, err
		}

		select {
		case event, ok := <-feed:
			if !ok {
				return delivered, nil
			}
			if err := push(ctx, event); err != nil {
				return delivered, err
			}
			delivered++
		case <-ctx.Done():
			return delivered, ctx.Err()
		}
	}
}
```

## Walkthrough

- **Whole feed.** Three events are received and pushed, then the closed channel yields `ok == false` and the relay ends with a nil error. A closed feed is a normal end of stream, not a failure.
- **Subscriber disconnects.** The second push cancels the context and still succeeds, so `delivered` reaches 2. Two buffered events remain in the feed, so without the pre-select guard the next `select` would have had both arms ready and might have pushed a third event to a closed connection. With the guard, `context.Canceled` comes back every single run.
- **Connection reset.** The push fails before the increment, so the count reflects what the subscriber actually received, and the writer's error travels back untouched.
- **Idle feed, gone subscriber.** This is the case the whole design exists for: an open, empty channel. A bare `<-feed` would block forever and leak the goroutine; the guard (and, in the live-cancellation case, the `Done` arm) returns immediately.
- The `Done` arm is not redundant with the guard: the guard catches a context that was *already* finished, the arm catches one that finishes *while* the relay is parked waiting for an event.

## Pitfalls

- Receiving with `event := <-feed` and no `ok`: a closed channel then yields `""` forever and the loop spins at full speed, delivering empty events.
- Omitting the `Done` arm and relying only on the pre-loop guard — the relay is then uncancellable for exactly as long as the feed is quiet, which is most of its life.
- Omitting the guard and keeping only the `Done` arm: correct, but non-deterministic when the feed is non-empty and the context is done. Tests that assert an exact delivery count will flake.
- Counting before the push succeeds, so the metric claims events the subscriber never got.
- Returning `ctx.Err()` when the feed closes: nothing went wrong, and the caller will log a phantom cancellation.
