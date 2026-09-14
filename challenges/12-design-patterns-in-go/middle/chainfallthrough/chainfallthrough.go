// Package chainfallthrough — Gopher Workplace challenge.
package chainfallthrough

// Request is routed along the chain.
type Request struct {
	Path string
	User string
}

// Response is the answer produced by whichever handler claimed the request.
type Response struct {
	Status int
	Body   string
}

// NotFound is the response of the built-in terminal handler, used when a Chain
// was built without one.
var NotFound = Response{Status: 404, Body: "not found"}

// Handler tries to answer a Request. The bool reports whether it claimed the
// request; when it is false the Response must be ignored.
type Handler interface {
	Handle(req Request) (Response, bool)
}

// HandlerFunc adapts a function to Handler.
type HandlerFunc func(Request) (Response, bool)

// Handle implements Handler.
func (f HandlerFunc) Handle(req Request) (Response, bool) { return f(req) }

// PrefixHandler claims requests whose Path starts with Prefix.
type PrefixHandler struct {
	Prefix string
	Reply  Response
}

// Handle implements Handler.
func (h PrefixHandler) Handle(req Request) (Response, bool) {
	if len(req.Path) < len(h.Prefix) || req.Path[:len(h.Prefix)] != h.Prefix {
		return Response{}, false
	}
	return h.Reply, true
}

// Chain routes a request past its handlers and, if none of them claims it, past
// a terminal handler that always answers.
type Chain struct {
	handlers []Handler
	terminal Handler
}

// New builds a Chain from handlers, in priority order, with terminal as the
// last resort.
//
// New takes its own copy of handlers, so changing the caller's slice afterwards
// must not change the chain. A nil terminal means the built-in one, which
// answers NotFound.
//
// Examples:
//
//	New(nil, nil).Handle(Request{})                  => NotFound
//	New([]Handler{api}, nil).Handle(apiRequest)      => api's response
func New(handlers []Handler, terminal Handler) *Chain {
	// TODO(candidate): store a copy of handlers and settle the terminal handler.
	panic("not implemented")
}

// Len reports how many non-terminal handlers the chain holds.
func (c *Chain) Len() int {
	// TODO(candidate): report the number of stored handlers.
	panic("not implemented")
}

// Handle walks the handlers in order and returns the response of the first one
// that claims req. A nil handler in the chain is skipped rather than called.
//
// If no handler claims the request it falls through to the terminal handler,
// whose response is used whatever its bool says — the terminal handler is the
// end of the line and always answers. The terminal handler must not run when a
// handler claimed the request.
//
// Examples:
//
//	c := New([]Handler{PrefixHandler{"/api", ok}}, nil)
//	c.Handle(Request{Path: "/api/x"})  => ok
//	c.Handle(Request{Path: "/other"})  => NotFound
func (c *Chain) Handle(req Request) Response {
	// TODO(candidate): first claim wins, otherwise fall through to the terminal.
	panic("not implemented")
}
