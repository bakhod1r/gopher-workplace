// Package childcancel — Gopher Workplace challenge.
package childcancel

import (
	"context"
	"time"
)

// RequestContext builds the context every handler runs under: the request's
// budget on top of the server's own lifetime.
//
// The returned cancel func belongs to the caller — the handler calls it when the
// response has been written, which releases the timer early instead of leaving
// it armed for the rest of the budget.
//
// Examples:
//
//	ctx, cancel := RequestContext(srvCtx, time.Second)  => a live context
func RequestContext(server context.Context, budget time.Duration) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(server, budget)

	// CHANGE CODE BELOW THIS LINE
	// Make sure the timer is always released.
	defer cancel()

	return ctx, cancel
	// CHANGE CODE ABOVE THIS LINE
}
