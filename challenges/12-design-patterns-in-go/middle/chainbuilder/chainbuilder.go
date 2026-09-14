// Package chainbuilder — Gopher Workplace challenge.
package chainbuilder

// Request is routed along the chain.
type Request struct {
	Kind   string
	Amount int
}

// Handler tries to answer a Request. The bool reports whether it claimed the
// request; when it is false the string must be ignored.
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

// Link is one node of a built chain: a handler plus the link to try next.
// A nil *Link is the empty chain and every method below tolerates it.
type Link struct {
	handler Handler
	next    *Link
}

// Build turns a slice of handlers into a linked chain, keeping the slice order,
// and returns its head. Nil handlers are dropped rather than linked, so
// Build(nil) and a slice of only nil handlers both return nil.
//
// The returned chain is independent of the caller's slice: writing to that slice
// afterwards must not change the chain.
//
// Examples:
//
//	Build(nil)                       => nil
//	Build([]Handler{a, b}).Len()     => 2
//	Build([]Handler{a, nil, b}).Len() => 2
func Build(handlers []Handler) *Link {
	// TODO(candidate): link the handlers in order and return the head.
	panic("not implemented")
}

// Len reports how many links the chain holds. The empty chain has length 0.
func (l *Link) Len() int {
	// TODO(candidate): count the links, tolerating a nil receiver.
	panic("not implemented")
}

// Next returns the link that would be tried after l, or nil at the end of the
// chain — and nil for the empty chain.
func (l *Link) Next() *Link {
	// TODO(candidate): return the next link, tolerating a nil receiver.
	panic("not implemented")
}

// Handle walks the chain from l and returns the answer of the first link whose
// handler claims req. Links after the winner are not consulted. The empty chain,
// and a chain nobody claims from, answers ("", false).
//
// Examples:
//
//	c := Build([]Handler{KindHandler{"cash", "paid"}, KindHandler{"card", "charged"}})
//	c.Handle(Request{Kind: "card"})  => "charged", true
//	c.Handle(Request{Kind: "wire"})  => "", false
//	(*Link)(nil).Handle(Request{})   => "", false
func (l *Link) Handle(req Request) (string, bool) {
	// TODO(candidate): walk the chain, first claim wins.
	panic("not implemented")
}
