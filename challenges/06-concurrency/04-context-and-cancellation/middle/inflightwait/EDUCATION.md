# Waiting on a WaitGroup, with a Deadline

## Intuition

`sync` primitives predate `context` and none of them take one: `WaitGroup.Wait`, `Mutex.Lock`, and `Cond.Wait` all block unconditionally. The general escape hatch is always the same shape — run the blocking call on a goroutine whose only job is to convert "it returned" into a channel signal, then `select` that channel against `ctx.Done()`. Channels are the only thing `select` understands, so everything you want to wait on with a deadline has to become one.

The part people worry about is the goroutine left behind when the timeout wins. It is not a leak: it is still blocked in `Wait`, and it returns the moment the last handler calls `Done`. Then it closes a channel nobody is listening to any more — which is legal and free — and exits.

## Approach

1. `closeListeners()` first, always.
2. `drained := make(chan struct{})`.
3. `go func() { inflight.Wait(); close(drained) }()`.
4. `select { case <-drained: return true, nil; case <-ctx.Done(): return false, ctx.Err() }`.

## Solution

```go
import (
	"context"
	"sync"
)

// CloseListeners stops the server accepting new connections. It runs before the
// wait begins, exactly once, and never after the wait has ended.
type CloseListeners func()

// DrainInflight performs the wait half of a graceful shutdown: listeners are
// closed so no new request can arrive, and then the handlers still running are
// given until ctx ends to finish.
//
// sync.WaitGroup cannot be waited on with a context — Wait blocks and nothing
// can interrupt it — so the wait is moved to a goroutine that closes a channel,
// and the channel is selected against ctx.Done(). That goroutine finishes on
// its own once the handlers do, whichever branch the select takes.
//
// It reports true when every in-flight request finished within the grace
// period, and false plus ctx.Err() when the grace period ran out first. A
// caller whose context is already finished still closes the listeners: a server
// that is going down must stop accepting either way.
//
// Examples:
//
//	DrainInflight(ctx, wg with nothing in flight, close) => true, nil
//	DrainInflight(expired ctx, wg with 1 handler, close) => false, context.DeadlineExceeded
//	DrainInflight(cancelled ctx, wg with 1 handler, close) => false, context.Canceled
func DrainInflight(ctx context.Context, inflight *sync.WaitGroup, closeListeners CloseListeners) (bool, error) {
	closeListeners()

	drained := make(chan struct{})
	go func() {
		inflight.Wait()
		close(drained)
	}()

	select {
	case <-drained:
		return true, nil
	case <-ctx.Done():
		return false, ctx.Err()
	}
}
```

## Walkthrough

- **Nothing in flight.** `Wait` returns immediately, the channel closes, and the select takes the drained branch. A live context with no deadline can never make the other arm ready, so the outcome is not a coin flip.
- **Handlers finish in time.** The handlers are still running when `DrainInflight` is called; the wait goroutine parks in `Wait` and wakes when the last `Done` lands. Two handlers or five, the shape is identical.
- **Grace period expires.** One handler never finishes and the context is already expired, so the `ctx.Done()` arm wins and the caller learns `(false, context.DeadlineExceeded)` — the signal for "log the abandoned requests and exit anyway". The abandoned wait goroutine ends later, when the test releases the handler.
- **Cancelled shutdown.** Same path with `context.Canceled`, which distinguishes "the operator pressed Ctrl-C twice" from "the grace period ran out".
- **Listeners always close.** Every case asserts exactly one call. Returning early on a finished context — before closing the listeners — would leave a dying process accepting connections it cannot serve, which is the worst possible shutdown.

## Pitfalls

- Calling `inflight.Wait()` directly and hoping the grace period is enough: the process gets `SIGKILL`ed mid-request instead of exiting cleanly.
- Guarding on `ctx.Err()` at the top and returning before closing the listeners — new connections keep arriving at a server that is going away.
- Sending a value on `drained` instead of closing it. With a buffered channel it happens to work; with an unbuffered one the waiter blocks forever when the timeout branch already returned. `close` is unambiguous and needs no buffer.
- Fearing the leftover goroutine and adding a `defer` to "clean it up". There is nothing to clean: it is blocked in `Wait` and will end when the work does.
- Reusing the `WaitGroup` for a second drain. Once you have returned false, handlers are still calling `Done` on it; a concurrent `Add` from a new phase is a documented misuse.
