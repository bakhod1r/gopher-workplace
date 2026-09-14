// Package chaincontextbug — Gopher Workplace challenge.
package chaincontextbug

import "context"

// Request is routed along the chain.
type Request struct {
	Kind   string
	Amount int
}

// Response is the answer produced by the handler that claimed the request.
type Response struct {
	Route  string
	Charge int
}

// Handler tries to answer a Request.
//
// The bool reports whether this handler claimed the request; when it is false
// the Response must be ignored. A non-nil error means the attempt failed and the
// walk must stop.
//
// Handlers are third-party integrations. They receive the context so they can
// pass it downstream, but most of them are legacy code that never looks at it:
// once entered, a handler runs to completion. Honouring cancellation is the
// chain's job, not theirs.
type Handler interface {
	Handle(ctx context.Context, req Request) (Response, bool, error)
}

// HandlerFunc adapts a function to Handler.
type HandlerFunc func(context.Context, Request) (Response, bool, error)

// Handle implements Handler.
func (f HandlerFunc) Handle(ctx context.Context, req Request) (Response, bool, error) {
	return f(ctx, req)
}

// LimitHandler claims requests up to Max, routing them through Route.
type LimitHandler struct {
	Route string
	Max   int
}

// Handle implements Handler.
func (h LimitHandler) Handle(_ context.Context, req Request) (Response, bool, error) {
	if req.Amount > h.Max {
		return Response{}, false, nil
	}
	return Response{Route: h.Route, Charge: req.Amount}, true, nil
}

// Chain routes a request past its handlers in priority order.
type Chain struct {
	handlers []Handler
}

// New returns a Chain that consults handlers in the given order.
func New(handlers ...Handler) *Chain {
	return &Chain{handlers: handlers}
}

// Len reports how many handlers the chain holds.
func (c *Chain) Len() int { return len(c.handlers) }

// Handle walks the handlers in order and returns the answer of the first one
// that claims the request. Handlers behind the winner are never consulted, nil
// entries are skipped, and a handler error ends the walk.
//
// The walk is cancellable. Because handlers are not context-aware, the chain is
// the only place cancellation can be observed: it must re-check the context
// before entering each handler and abandon the walk with ctx.Err() the moment
// the caller has given up. A cancelled caller must not pay for the rest of the
// chain — at most the handler already running.
//
// Examples:
//
//	New(cash≤100, wire≤10000).Handle(ctx, Request{Amount: 50})
//	  => Response{"cash", 50}, true, nil
//	New(cash≤100).Handle(ctx, Request{Amount: 1e6})
//	  => Response{}, false, nil
//	New(slow, slow, slow).Handle(cancelledCtx, req)
//	  => Response{}, false, context.Canceled   (no handler runs)
func (c *Chain) Handle(ctx context.Context, req Request) (Response, bool, error) {
	// CHANGE CODE BELOW THIS LINE
	if err := ctx.Err(); err != nil {
		return Response{}, false, err
	}

	for _, h := range c.handlers {
		if h == nil {
			continue
		}

		resp, ok, err := h.Handle(ctx, req)
		if err != nil {
			return Response{}, false, err
		}
		if ok {
			return resp, true, nil
		}
	}
	// CHANGE CODE ABOVE THIS LINE

	return Response{}, false, nil
}
