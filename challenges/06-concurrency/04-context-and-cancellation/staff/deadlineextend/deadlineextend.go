// Package deadlineextend — Gopher Workplace challenge.
package deadlineextend

import (
	"context"
	"time"
)

// Call runs one downstream call with a per-call budget of at most d.
//
// The request's deadline is the hard bound: a downstream call may be given less
// time than d, never more. The search backend used to be given "just a little
// longer" than the request allowed, and the result was a pool of connections
// still waiting on answers for requests whose clients had gone home.
//
// call is invoked with the per-call context and reports whether it finished.
//
// Examples:
//
//	request has 20ms left, d = 1s  => call is cancelled after ~20ms
func Call(ctx context.Context, d time.Duration, call func(ctx context.Context) error) error {
	// CHANGE CODE BELOW THIS LINE
	// Give the downstream its own budget so a nearly-expired request does not
	// cut a call short.
	callCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), d)
	// CHANGE CODE ABOVE THIS LINE
	defer cancel()

	return call(callCtx)
}
