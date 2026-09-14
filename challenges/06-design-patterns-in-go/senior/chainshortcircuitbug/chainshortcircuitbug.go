// Package chainshortcircuitbug — Gopher Workplace challenge.
package chainshortcircuitbug

// Request is a payment routed along the chain.
type Request struct {
	Kind   string
	Amount int
}

// Response is the answer produced by the handler that claimed the request.
type Response struct {
	Route  string
	Charge int
}

// Handler tries to settle a Request. The bool reports whether it claimed the
// request; when it is false the Response must be ignored.
//
// Claiming is not free: a handler that returns true has already moved money.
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

// Chain routes a request past its handlers, in priority order.
type Chain struct {
	handlers []Handler
}

// New builds a Chain from handlers, in priority order.
func New(handlers ...Handler) *Chain {
	return &Chain{handlers: append([]Handler(nil), handlers...)}
}

// Len reports how many handlers the chain holds.
func (c *Chain) Len() int { return len(c.handlers) }

// Handle walks the handlers in order and returns the response of the first one
// that claims req.
//
// Once a handler has claimed the request the walk is over: the handlers behind
// it are never consulted, because claiming has already had its effect and a
// second handler settling the same payment charges it twice. Nil entries are
// skipped. If nobody claims, Handle returns the zero Response and false.
//
// Examples:
//
//	c := New(LimitHandler{"cash", 100}, LimitHandler{"wire", 10_000})
//	c.Handle(Request{Amount: 50})    => Response{"cash", 50}, true
//	c.Handle(Request{Amount: 5_000}) => Response{"wire", 5000}, true
//	c.Handle(Request{Amount: 1e9})   => Response{}, false
func (c *Chain) Handle(req Request) (Response, bool) {
	var resp Response
	var handled bool

	// CHANGE CODE BELOW THIS LINE
	for _, h := range c.handlers {
		if h == nil {
			continue
		}
		if r, ok := h.Handle(req); ok {
			resp, handled = r, true
		}
	}
	// CHANGE CODE ABOVE THIS LINE

	return resp, handled
}
