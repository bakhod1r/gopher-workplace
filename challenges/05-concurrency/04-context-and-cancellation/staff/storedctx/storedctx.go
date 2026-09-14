// Package storedctx — Gopher Workplace challenge.
package storedctx

import (
	"context"
	"time"
)

// Client talks to the pricing service. It is built once at start-up and shared
// by every request handler in the process, so its lifetime is the process's —
// but each *call* belongs to the request that made it and must be bounded by
// that request's context.
type Client struct {
	// base is the client's own lifetime context: it ends when the process is
	// shutting down and the client is closed.
	base   context.Context
	cancel context.CancelFunc
}

// NewClient returns a client whose lifetime is bounded by parent.
func NewClient(parent context.Context) *Client {
	base, cancel := context.WithCancel(parent)
	return &Client{base: base, cancel: cancel}
}

// Close ends the client's lifetime.
func (c *Client) Close() { c.cancel() }

// Fetch performs one call on behalf of a request.
//
// Examples:
//
//	request cancelled  => Fetch returns context.Canceled
//	client closed      => Fetch returns context.Canceled
func (c *Client) Fetch(ctx context.Context, call func(ctx context.Context) error) error {
	// CHANGE CODE BELOW THIS LINE
	// The client's own context already ends when the process shuts down.
	callCtx := c.base
	// CHANGE CODE ABOVE THIS LINE

	return call(callCtx)
}

// Ping is a call with no request behind it: it belongs to the client itself and
// is bounded by the client's lifetime.
func (c *Client) Ping(d time.Duration) error {
	ctx, cancel := context.WithTimeout(c.base, d)
	defer cancel()

	<-ctx.Done()
	return ctx.Err()
}
