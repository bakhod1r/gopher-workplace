// Package chainhandlers — Gopher Workplace challenge.
package chainhandlers

// Request is the thing being routed along the chain.
type Request struct {
	Kind   string
	Amount int
}

// Handler tries to answer a Request. The bool reports whether this handler
// claimed the request; when it is false the string must be ignored.
type Handler interface {
	Handle(req Request) (string, bool)
}

// HandlerFunc adapts a function to Handler.
type HandlerFunc func(Request) (string, bool)

// Handle implements Handler.
func (f HandlerFunc) Handle(req Request) (string, bool) { return f(req) }

// KindHandler claims every request whose Kind matches, answering with Reply.
type KindHandler struct {
	Kind  string
	Reply string
}

// Handle implements Handler.
func (h KindHandler) Handle(req Request) (string, bool) {
	if req.Kind != h.Kind {
		return "", false
	}
	return h.Reply, true
}

// Chain walks handlers in order and returns the answer of the first one that
// claims the request. Handlers after the winner are never consulted, and a nil
// handler in the slice is skipped rather than being called.
//
// If no handler claims the request, Chain returns ("", false).
//
// Examples:
//
//	hs := []Handler{KindHandler{"cash", "paid in cash"}, KindHandler{"card", "charged"}}
//	Chain(hs, Request{Kind: "card"})  => "charged", true
//	Chain(hs, Request{Kind: "wire"})  => "", false
//	Chain(nil, Request{Kind: "card"}) => "", false
func Chain(handlers []Handler, req Request) (string, bool) {
	// TODO(candidate): return the first claimed answer, skipping nil handlers.
	panic("not implemented")
}

// First returns the index of the handler that would claim req, or -1 if none
// would. It must consult the handlers in the same order as Chain.
//
// Examples:
//
//	First([]Handler{KindHandler{"a", "x"}, KindHandler{"b", "y"}}, Request{Kind: "b"}) => 1
//	First(nil, Request{Kind: "b"})                                                     => -1
func First(handlers []Handler, req Request) int {
	// TODO(candidate): report which handler claims req.
	panic("not implemented")
}
