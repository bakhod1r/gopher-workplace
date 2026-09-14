// Package chainrebuildbug — Gopher Workplace challenge.
package chainrebuildbug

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

// Handler tries to answer a Request. The bool reports whether it claimed the
// request; when it is false the Response must be ignored.
type Handler interface {
	Handle(req Request) (Response, bool)
}

// HandlerFunc adapts a function to Handler.
type HandlerFunc func(Request) (Response, bool)

// Handle implements Handler.
func (f HandlerFunc) Handle(req Request) (Response, bool) { return f(req) }

// LimitHandler claims requests up to Max, routing them through Route.
type LimitHandler struct {
	Route string
	Max   int
}

// Handle implements Handler.
func (h LimitHandler) Handle(req Request) (Response, bool) {
	if req.Amount > h.Max {
		return Response{}, false
	}
	return Response{Route: h.Route, Charge: req.Amount}, true
}

// unhandled sits at the end of every chain: it claims nothing, which is how the
// chain reports that no handler wanted the request.
var unhandled Handler = HandlerFunc(func(Request) (Response, bool) {
	return Response{}, false
})

// link is one node of a built chain: a handler plus the handler to try next.
type link struct {
	h    Handler
	next Handler
}

// Handle tries this link's handler and, if it declines, passes the request on.
func (l *link) Handle(req Request) (Response, bool) {
	if resp, ok := l.h.Handle(req); ok {
		return resp, true
	}
	return l.next.Handle(req)
}

// build links handlers into a chain in priority order and returns the head.
// Nil handlers are dropped. Each link is a heap allocation, so building is
// linear in the number of handlers.
func build(handlers []Handler) Handler {
	head := unhandled
	for i := len(handlers) - 1; i >= 0; i-- {
		if handlers[i] == nil {
			continue
		}
		head = &link{h: handlers[i], next: head}
	}
	return head
}

// Router routes requests past a fixed, immutable set of handlers.
type Router struct {
	handlers []Handler
	head     Handler
}

// New returns a Router that consults handlers in the given order.
//
// The handler set is fixed for the lifetime of the Router — there is no way to
// add, remove or reorder handlers afterwards — so the linked chain it implies is
// fixed too and is built here, once.
func New(handlers ...Handler) *Router {
	r := &Router{handlers: handlers}
	r.head = build(r.handlers)
	return r
}

// Len reports how many handlers the router holds.
func (r *Router) Len() int { return len(r.handlers) }

// Route walks the chain and returns the answer of the first handler that claims
// the request. Handlers behind the winner are never consulted, nil entries are
// skipped, and an unclaimed request yields the zero Response and false.
//
// Route is on the hot path: it is called millions of times per Router, once per
// request. Its cost must not grow with the number of handlers — routing a
// request through a 64-rail router must allocate no more than routing one
// through a 16-rail router.
//
// Examples:
//
//	New(cash≤100, wire≤10000).Route(Request{Amount: 50})
//	  => Response{"cash", 50}, true
//	New(cash≤100).Route(Request{Amount: 1e6})   => Response{}, false
//	New().Route(Request{Amount: 1})             => Response{}, false
func (r *Router) Route(req Request) (Response, bool) {
	// CHANGE CODE BELOW THIS LINE
	head := build(r.handlers)
	// CHANGE CODE ABOVE THIS LINE

	return head.Handle(req)
}
