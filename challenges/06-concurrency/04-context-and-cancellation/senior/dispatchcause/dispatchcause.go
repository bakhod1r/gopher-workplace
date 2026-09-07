// Package dispatchcause — Gopher Workplace challenge.
package dispatchcause

import (
	"context"
	"errors"
	"time"
)

// RunDispatch sends the batch of orders to the carrier.
type RunDispatch func(ctx context.Context) error

// ErrWindowClosed reports that the dispatch window ran out before the carrier
// accepted the batch. It is attached as the *cause* of the window's timeout, so
// the operator sees a business reason instead of a bare deadline error.
var ErrWindowClosed = errors.New("dispatch window closed")

// Dispatch runs one dispatch inside the window budget. The window is created
// with a cause, and whatever ends the run — the window closing, the operator
// cancelling, the carrier failing — must be reported as itself.
//
// Examples:
//
//	Dispatch(ctx, time.Minute, carrier that accepts) => nil
//	Dispatch(ctx, 0, carrier honouring its context)  => ErrWindowClosed
//	Dispatch(cancelled ctx, time.Minute, carrier)    => context.Canceled
func Dispatch(ctx context.Context, window time.Duration, run RunDispatch) error {
	runCtx, cancel := context.WithTimeoutCause(ctx, window, ErrWindowClosed)
	defer cancel()

	err := run(runCtx)
	if err == nil {
		return nil
	}
	if runCtx.Err() != nil {
		// CHANGE CODE BELOW THIS LINE
		return runCtx.Err()
		// CHANGE CODE ABOVE THIS LINE
	}
	return err
}
