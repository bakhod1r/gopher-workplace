# Cancel the Leader with a Cause

## Intuition

Plain cancellation is lossy. `ctx.Err()` has exactly two possible values, so by the time the signal reaches the bottom of a call stack the *reason* is gone: a graceful shutdown, a lost lease, and a client hang-up all look the same. `context.WithCancelCause` keeps the signal identical — everything that selects on `Done` is unchanged — while stapling an error to it that `context.Cause` can recover.

That is why the loop returns `context.Cause(leaderCtx)` rather than `leaderCtx.Err()`: the cause is the strictly better answer, and when nobody set one it degrades to exactly what `Err()` would have said.

## Approach

1. `leaderCtx, abandon := context.WithCancelCause(ctx)` and `defer abandon(nil)`.
2. Loop. Guard with `leaderCtx.Err()`, but *report* `context.Cause(leaderCtx)`.
3. Renew. On failure, `abandon(fmt.Errorf("%w: %w", ErrLeaseLost, err))` and return the cause.
4. Work. Return its error unchanged; return `(batches, nil)` when it reports done.
5. Otherwise `batches++`.

## Solution

```go
import (
	"context"
	"errors"
	"fmt"
)

// ErrLeaseLost reports that this replica is no longer the leader: the lease in
// the coordination store could not be renewed.
var ErrLeaseLost = errors.New("lease lost")

// Renew extends this replica's leadership lease by one term.
type Renew func(ctx context.Context) error

// Work processes one batch of leader-only work. It reports done=true when there
// is nothing left to do.
type Work func(ctx context.Context) (done bool, err error)

// RunLeaderLoop does leader-only work for as long as this replica holds the
// lease. Every batch is preceded by a renewal, and a failed renewal cancels the
// leader context *with a cause*, so every layer underneath stops for a reason
// it can report rather than for a bare "context canceled".
//
// It returns the number of batches completed and why the loop stopped:
// nil when the work ran out, an error wrapping ErrLeaseLost when leadership
// was lost, the work's own error, or the reason the caller's context ended.
//
// Examples:
//
//	RunLeaderLoop(ctx, renew, work with 3 batches)          => 3, nil
//	RunLeaderLoop(ctx, renew that fails on term 2, work)    => 1, ErrLeaseLost
//	RunLeaderLoop(cancelled ctx, renew, work)               => 0, context.Canceled
func RunLeaderLoop(ctx context.Context, renew Renew, work Work) (int, error) {
	leaderCtx, abandon := context.WithCancelCause(ctx)
	defer abandon(nil)

	batches := 0
	for {
		if leaderCtx.Err() != nil {
			return batches, context.Cause(leaderCtx)
		}

		if err := renew(leaderCtx); err != nil {
			abandon(fmt.Errorf("%w: %w", ErrLeaseLost, err))
			return batches, context.Cause(leaderCtx)
		}

		done, err := work(leaderCtx)
		if err != nil {
			return batches, err
		}
		if done {
			return batches, nil
		}
		batches++
	}
}
```

## Walkthrough

- **Three batches.** Four terms: three that renew-and-work, and a fourth whose work reports done. `abandon(nil)` fires on the way out and releases the context without inventing a cause.
- **Lease lost on term 2.** One batch is already committed, then the renewal fails. `abandon` stamps the cause, and `context.Cause` hands back an error that satisfies `errors.Is(err, ErrLeaseLost)` *and* `errors.Is(err, errStore)` — the `%w: %w` verb pair wraps both. Any goroutine that was selecting on `leaderCtx.Done()` also woke up, and can call `context.Cause` for the same explanation.
- **Batch failure.** A constraint violation is not a leadership problem, so it travels back unwrapped and the lease is left alone — `defer abandon(nil)` simply releases the context.
- **Operator steps the replica down.** The parent is cancelled during batch 1. The child's `Err()` is `context.Canceled`, and because no cause was set on the child, `context.Cause` walks up and reports the parent's `context.Canceled`. An expired parent deadline reports `context.DeadlineExceeded` the same way.
- **Already stopped.** The first guard fires before the first renewal: renewing a lease you are about to drop is a wasted round trip to etcd.

## Pitfalls

- Returning `leaderCtx.Err()` instead of `context.Cause(leaderCtx)`: the cause you carefully attached is discarded and the caller sees `context.Canceled`.
- Forgetting `defer abandon(nil)`: `go vet`'s lostcancel check flags it, and the child context stays attached to the parent until the parent itself ends.
- `defer abandon(ErrLeaseLost)`: that stamps a false cause on every successful exit. Cancelling with a cause after one is already set is a no-op, but cancelling on the happy path is a lie.
- Expecting `ctx.Err()` to return your cause. It never does — it is documented to return `Canceled` or `DeadlineExceeded` and nothing else.
- Cancelling *before* recording the cause (`abandon(nil)` then `abandon(err)`): only the first cause sticks.
