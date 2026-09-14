# The Audit Writer Nobody Could Cancel

## Intuition

An errgroup's cancellation is only as complete as its least careful worker. The delivery loop was written with `gctx` and works; the audit writer was added later, took the enclosing `ctx` because it was in scope, and became invisible to every failure in the group.

## Approach

1. Create the group once with `g, gctx := errgroup.WithContext(ctx)`.
2. Hand `gctx` to *every* `g.Go` worker, including the ones added later.
3. Let `g.Wait()` return the first error.
4. Guard the empty case before starting any worker.

## Solution

```go
// Package notifyworker — Gopher Workplace challenge.
package notifyworker

import (
	"context"
	"errors"

	"golang.org/x/sync/errgroup"
)

// Deliver pushes the notification to one channel: push, email, SMS.
type Deliver func(ctx context.Context, channel int) error

// WriteAudit records the delivery attempt in the audit log. It runs alongside
// the deliveries and, like them, must stop when the group is cancelled.
type WriteAudit func(ctx context.Context) error

// ErrNoChannels reports a notification with nowhere to go.
var ErrNoChannels = errors.New("no delivery channels configured")

// Notify delivers one notification over every configured channel while the
// audit record is written in parallel. All of it runs in one errgroup, so the
// first failure must stop every other worker — including the audit writer,
// which otherwise keeps a database transaction open on a delivery that already
// failed.
//
// Examples:
//
//	Notify(ctx, 3 channels, audit)          => nil
//	Notify(ctx, nil, audit)                 => ErrNoChannels
//	Notify(ctx, channel 0 failing, audit)   => errChannelDown (audit cancelled)
func Notify(ctx context.Context, channels []Deliver, audit WriteAudit) error {
	if len(channels) == 0 {
		return ErrNoChannels
	}
	g, gctx := errgroup.WithContext(ctx)

	for i, deliver := range channels {
		g.Go(func() error { return deliver(gctx, i) })
	}
	g.Go(func() error { return audit(gctx) })

	return g.Wait()
}
```

## Walkthrough

- `channel_failure_cancels_audit` starts a failing channel, a healthy one, and an audit writer that parks until its context ends.
- Channel 0 returns `errChannelDown`, and the group cancels `gctx`.
- With the defect, the audit writer is watching the caller's context, which nobody cancelled; its bounded wait runs out and it reports `errNotStopped` — in production, a transaction left open.
- Handing it `gctx` makes it observe `context.Canceled` at once, while `g.Wait()` still returns `errChannelDown`.

## Pitfalls

- The defect: the audit worker runs `audit(ctx)` instead of `audit(gctx)`. Fix: use the group context everywhere.
- Adding a worker to an existing group without checking which context the others use.
- Assuming `g.Wait()` returning is enough — a worker on a live context is still running after it.
- Treating the audit as fire-and-forget outside the group, which loses its error entirely.
