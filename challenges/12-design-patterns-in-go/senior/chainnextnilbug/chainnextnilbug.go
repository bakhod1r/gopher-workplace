// Package chainnextnilbug — Gopher Workplace challenge.
package chainnextnilbug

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

// Unhandled is the handler that sits at the end of every chain. It claims
// nothing, which is how a chain reports that nobody wanted the request.
var Unhandled Handler = HandlerFunc(func(Request) (Response, bool) {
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

// Build links handlers into a chain, keeping the given priority order, and
// returns the head. Nil handlers are dropped.
//
// The chain a caller gets back is always safe to call: handing it a request that
// nobody claims returns the zero Response and false rather than running off the
// end of the chain. Build with no handlers returns a chain that claims nothing.
//
// Examples:
//
//	Build().Handle(Request{Amount: 5})  => Response{}, false
//	Build(LimitHandler{"cash", 100}).Handle(Request{Amount: 5})
//	  => Response{"cash", 5}, true
//	Build(LimitHandler{"cash", 100}).Handle(Request{Amount: 5000})
//	  => Response{}, false
func Build(handlers ...Handler) Handler {
	// CHANGE CODE BELOW THIS LINE
	var next Handler
	// CHANGE CODE ABOVE THIS LINE

	for i := len(handlers) - 1; i >= 0; i-- {
		if handlers[i] == nil {
			continue
		}
		next = &link{h: handlers[i], next: next}
	}
	return next
}
