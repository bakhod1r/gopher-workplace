// Package decoratechain — Gopher Workplace challenge.
package decoratechain

import "strings"

// Handler turns a request into a response.
type Handler func(req string) string

// Middleware decorates a Handler.
type Middleware func(next Handler) Handler

// Tag returns a middleware that wraps the response in <name>…</name>.
func Tag(name string) Middleware {
	// TODO(candidate): return the middleware.
	panic("not implemented")
}

// Upper returns a middleware that upper-cases whatever the next handler returned.
func Upper() Middleware {
	// TODO(candidate): return the middleware.
	panic("not implemented")
}

// Trace returns a middleware appending name to *log before calling next, and
// appending name+":done" after it returns.
func Trace(log *[]string, name string) Middleware {
	// TODO(candidate): return the middleware.
	panic("not implemented")
}

// Reject returns a middleware that short-circuits: when the request equals block,
// it answers with msg and never calls next.
func Reject(block, msg string) Middleware {
	// TODO(candidate): return the middleware.
	panic("not implemented")
}

// Chain composes middlewares into one.
//
// The first middleware is the outermost: Chain(a, b, c)(h) behaves as
// a(b(c(h))), so a sees the request first and shapes the response last. Nil
// middlewares are skipped, and Chain of nothing returns a middleware that
// changes nothing. Chain never returns nil.
//
// Examples:
//
//	Chain(Tag("a"), Tag("b"))(echo)("x") => "<a><b>x</b></a>"
//	Chain(Upper(), Tag("b"))(echo)("x")  => "<B>X</B>"
//	Chain()(echo)("x")                   => "x"
func Chain(mw ...Middleware) Middleware {
	// TODO(candidate): compose the middlewares, outermost first.
	panic("not implemented")
}

// Echo is a handler returning the request unchanged.
func Echo(req string) string { return req }

// Shout is a handler returning the request with "!" appended.
func Shout(req string) string { return strings.TrimSpace(req) + "!" }
