// Package inflightwait — Gopher Workplace challenge.
package inflightwait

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
	// TODO(candidate): implement this.
	panic("not implemented")
}
